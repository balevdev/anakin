// SPDX-FileCopyrightText: Boyan Balev and contributors
// SPDX-License-Identifier: Elastic-2.0

package repo

import (
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func TestRootAgentsFileIsShort(t *testing.T) {
	t.Parallel()
	src, err := os.ReadFile(filepath.Join(repoRoot(t), "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(src), "\n"); n >= 100 {
		t.Errorf("AGENTS.md has %d lines, the limit is 99; move detail into a directory's AGENTS.md", n)
	}
}

func TestEveryTopLevelDirectoryHasAgentsFile(t *testing.T) {
	t.Parallel()
	buildOutputs := []string{"bin", "dist", "node_modules", "target"}
	root := repoRoot(t)
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") || slices.Contains(buildOutputs, e.Name()) {
			continue
		}
		if _, err := os.Stat(filepath.Join(root, e.Name(), "AGENTS.md")); err != nil {
			t.Errorf("%s/ needs an AGENTS.md: %v", e.Name(), err)
		}
	}
}

// TestLicenceHeaders covers source files whose format has comments.
func TestLicenceHeaders(t *testing.T) {
	t.Parallel()
	names := []string{"Makefile", "Dockerfile", ".gitignore"}
	extensions := []string{
		".css", ".go", ".js", ".proto", ".rs", ".sh", ".sql", ".svelte", ".toml", ".ts", ".yaml", ".yml",
	}
	walkRepo(t, func(path string, src []byte) {
		if !slices.Contains(names, filepath.Base(path)) && !slices.Contains(extensions, filepath.Ext(path)) {
			return
		}
		lines := strings.SplitN(string(src), "\n", 6)
		head := strings.Join(lines[:min(len(lines), 5)], "\n")
		if !strings.Contains(head, "SPDX-FileCopyrightText: Boyan Balev and contributors") ||
			!strings.Contains(head, "SPDX-License-Identifier: Elastic-2.0") {
			t.Errorf("%s: the first five lines need the two SPDX lines from CONTRIBUTING.md", path)
		}
	})
}

func TestWalkFiles(t *testing.T) {
	t.Parallel()
	root := fstest.MapFS{}
	for _, path := range []string{
		".claude/worktrees/x/main.go", ".git/config", ".github/workflows/verify.yml", ".golangci.yml",
		"bin/tool.go", "internal/apps/bin/bin.go", "web/node_modules/x/index.js", "web/.svelte-kit/app.js",
	} {
		root[path] = &fstest.MapFile{}
	}
	var got []string
	if err := walkFiles(root, func(path string, _ []byte) { got = append(got, path) }); err != nil {
		t.Fatal(err)
	}
	want := []string{".github/workflows/verify.yml", ".golangci.yml", "internal/apps/bin/bin.go"}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestToolsAreRebuilt covers a tool that was deleted after it was built.
func TestToolsAreRebuilt(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	var tools []string
	for _, path := range []string{"Makefile", "tools/go.mod", "tools/go.sum", "tools/zizmor.sha256"} {
		src, err := os.ReadFile(filepath.Join(repoRoot(t), path))
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(dir, path), string(src))
		if path == "tools/go.mod" {
			for _, m := range regexp.MustCompile(`(?m)^\t(\S+?)(?:/v\d+)?$`).FindAllSubmatch(src, -1) {
				tools = append(tools, filepath.Base(string(m[1])))
			}
		}
	}
	if !slices.Contains(tools, "golangci-lint") {
		t.Fatalf("read tools %q from tools/go.mod, want golangci-lint among them", tools)
	}
	tools = append(tools, "zizmor")
	for _, tool := range tools {
		writeFile(t, filepath.Join(dir, "bin", tool), "")
	}
	run := func(flag string) int {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), "make", flag, "tools")
		cmd.Dir, cmd.Env = dir, cleanEnv()
		out, err := cmd.CombinedOutput()
		if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() > 1 {
			t.Fatalf("make %s tools: %v\n%s", flag, err, out)
		}
		return cmd.ProcessState.ExitCode()
	}
	// --touch marks the tools as built, --question exits 1 if they are not.
	run("--touch")
	if code := run("--question"); code != 0 {
		t.Fatalf("make would rebuild tools that exist (exit %d)", code)
	}
	for _, tool := range tools {
		if err := os.Remove(filepath.Join(dir, "bin", tool)); err != nil {
			t.Fatal(err)
		}
		if code := run("--question"); code != 1 {
			t.Errorf("make would not rebuild a deleted %s (exit %d)", tool, code)
		}
		run("--touch")
	}
}

// TestWorkflows requires that pull requests run both gates and nothing else
// (I-PL-2), and that every action is pinned to a commit.
func TestWorkflows(t *testing.T) {
	t.Parallel()
	workflows := map[string]string{}
	walkRepo(t, func(path string, src []byte) {
		if filepath.ToSlash(filepath.Dir(path)) == ".github/workflows" {
			workflows[path] = string(src)
		}
	})
	for _, p := range workflowProblems(workflows) {
		t.Error(p)
	}
}

func TestWorkflowProblems(t *testing.T) {
	t.Parallel()
	const (
		verify  = "      - run: make verify\n"
		e2e     = "      - run: make e2e\n"
		trigger = "on:\n  pull_request:\njobs:\n"
		ref     = "          ref: ${{ github.event.pull_request.head.sha }}\n"
	)
	tests := []struct {
		name      string
		workflows map[string]string
		want      []string // part of each problem, in order
	}{
		{"both gates", map[string]string{"a": trigger + verify + e2e}, nil},
		{"one gate per workflow", map[string]string{"a": trigger + verify, "b": trigger + e2e}, nil},
		{"inline trigger", map[string]string{"a": "on: [push, pull_request]\n" + verify + e2e}, nil},
		{"named step", map[string]string{"a": trigger + "      - name: x\n        run: make verify\n" + e2e}, nil},
		{"no workflow", nil, []string{`run "make verify"`, `run "make e2e"`}},
		{"no verify", map[string]string{"a": trigger + e2e + e2e}, []string{`run "make verify"`}},
		{"no e2e", map[string]string{"a": trigger + verify}, []string{`run "make e2e"`}},
		{"commented gate", map[string]string{"a": trigger + verify + "      # - run: make e2e\n"}, []string{`run "make e2e"`}},
		{
			"gates only on push",
			map[string]string{"a": "on:\n  push:\njobs:\n" + ref + verify + e2e},
			[]string{`run "make verify"`, `run "make e2e"`},
		},
		{"third command", map[string]string{"a": trigger + verify + e2e + "      - run: make lint\n"}, []string{`"make lint"`}},
		{"tag instead of SHA", map[string]string{"a": trigger + verify + e2e + "      - uses: x/y@v1\n"}, []string{"x/y@v1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := workflowProblems(tt.workflows)
			if !slices.EqualFunc(got, tt.want, strings.Contains) {
				t.Errorf("got problems %q, want %q", got, tt.want)
			}
		})
	}
}

// workflowProblems takes the workflow sources by path.
func workflowProblems(workflows map[string]string) []string {
	step := regexp.MustCompile(`(?m)^\s*(?:- )?(run|uses):\s*(.*)$`)
	pinned := regexp.MustCompile(`^[\w./-]+@[0-9a-f]{40} # v\S+$`)
	trigger := regexp.MustCompile(`(?m)^(on:.*\bpull_request\b|\s+(- )?pull_request:?\s*$)`)
	gates := []string{"make verify", "make e2e"}
	var problems, ran []string
	for _, path := range slices.Sorted(maps.Keys(workflows)) {
		src := workflows[path]
		// Broader than the trigger, so an unusual way to write it is still checked.
		pullRequest := strings.Contains(src, "pull_request")
		onPullRequest := trigger.MatchString(src)
		for _, m := range step.FindAllStringSubmatch(src, -1) {
			if m[1] == "run" && onPullRequest {
				ran = append(ran, m[2])
			}
			switch {
			case m[1] == "uses" && !pinned.MatchString(m[2]):
				problems = append(problems, fmt.Sprintf("%s: pin %q to a commit SHA with a version comment", path, m[2]))
			case m[1] == "run" && pullRequest && !slices.Contains(gates, m[2]):
				problems = append(problems, fmt.Sprintf("%s: pull requests run only %q, not %q", path, gates, m[2]))
			}
		}
	}
	for _, gate := range gates {
		if !slices.Contains(ran, gate) {
			problems = append(problems, fmt.Sprintf("no pull request workflow has the step run %q", gate))
		}
	}
	return problems
}
