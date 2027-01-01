// SPDX-FileCopyrightText: Boyan Balev and contributors
// SPDX-License-Identifier: Elastic-2.0

package repo

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestDependencyAllowlist(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	if _, err := os.Stat(filepath.Join(root, "deps.allow")); err != nil {
		t.Fatal(err)
	}
	contexts := slices.DeleteFunc(contextDirs(t), func(name string) bool { return name == "kernel" })
	for _, p := range dependencyProblems(t, root, append(contexts, "platform", "surface")) {
		t.Error(p)
	}
}

func TestDependencyProblems(t *testing.T) {
	t.Parallel()
	const (
		none   = "module example.com/m\n\ngo 1.27.0\n"
		direct = none + "\nrequire example.com/a v1.0.0\n"
		line   = "example.com/a apps parses release files\n"
	)
	mods := func(root, api, sdk string) map[string]string {
		return map[string]string{"go.mod": root, "api/go.mod": api, "sdk/go.mod": sdk}
	}
	with := func(files map[string]string, allow string) map[string]string {
		files["deps.allow"] = allow
		return files
	}
	tests := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"no dependencies", with(mods(none, none, none), ""), nil},
		{"listed", with(mods(direct, none, none), line), nil},
		{"one line for two modules", with(mods(direct, direct, none), line), nil},
		{"indirect", with(mods(none+"\nrequire example.com/b v1.0.0 // indirect\n", none, none), ""), nil},
		{"no list", mods(none, none, none), []string{"deps.allow"}},
		{"B1 unlisted in the root", with(mods(direct, none, none), ""), []string{"example.com/a", "go.mod"}},
		{"B1 unlisted in api", with(mods(none, direct, none), ""), []string{"example.com/a", "api/go.mod"}},
		{"B1 unlisted in sdk", with(mods(none, none, direct), ""), []string{"example.com/a", "sdk/go.mod"}},
		{"B1 look-alike path", with(mods(direct, none, none), "example.com/a/v2 apps parses\n"), []string{"example.com/a ", "go.mod"}},
		{"B2 stale", with(mods(none, none, none), line), []string{"example.com/a", "deps.allow"}},
		{"B2 only indirect", with(mods(none+"\nrequire example.com/a v1.0.0 // indirect\n", none, none), line), []string{"example.com/a"}},
		{"B3 unknown context", with(mods(direct, none, none), "example.com/a kernel parses\n"), []string{"example.com/a", "kernel"}},
		{"B3 no reason", with(mods(direct, none, none), "example.com/a apps\n"), []string{"example.com/a", "reason"}},
		{"B3 duplicate", with(mods(direct, none, none), line+line), []string{"example.com/a", "duplicate"}},
		{"replaced by a local copy", with(mods(direct+"\nreplace example.com/a => ./a\n", none, none), line), nil},
		{"B1 replaced by a fork", with(mods(direct+"\nreplace example.com/a => example.com/fork v1.0.0\n", none, none), line), []string{"example.com/fork", "go.mod"}},
		{"B1 tool", with(mods(none, none+"\ntool example.com/t/cmd\n", none), ""), []string{"example.com/t/cmd", "api/go.mod", "tools/go.mod"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			for path, src := range tt.files {
				writeFile(t, filepath.Join(dir, path), src)
			}
			requireProblems(t, dependencyProblems(t, dir, []string{"apps", "platform"}), tt.want)
		})
	}
}

func requireProblems(t *testing.T, got, want []string) {
	t.Helper()
	if (len(got) == 0) != (len(want) == 0) {
		t.Errorf("got problems %q, want %q", got, want)
	}
	for _, w := range want {
		if !strings.Contains(strings.Join(got, "\n")+"\n", w) {
			t.Errorf("no problem names %q: %q", w, got)
		}
	}
}

func dependencyProblems(t *testing.T, root string, contexts []string) []string {
	t.Helper()
	src, err := os.ReadFile(filepath.Join(root, "deps.allow"))
	if err != nil {
		return []string{err.Error()}
	}
	var problems []string
	used := map[string]bool{}
	for line := range strings.Lines(string(src)) {
		fields := strings.Fields(line)
		if len(fields) < 3 {
			problems = append(problems, fmt.Sprintf("deps.allow: %q is not a module, a context and a reason", strings.TrimSpace(line)))
			continue
		}
		name, context := fields[0], fields[1]
		if !slices.Contains(contexts, context) {
			problems = append(problems, fmt.Sprintf("deps.allow: %s has context %q, want one of %q", name, context, contexts))
		}
		if _, ok := used[name]; ok {
			problems = append(problems, "deps.allow: duplicate line for "+name)
		}
		used[name] = false
	}
	for _, file := range []string{"go.mod", "api/go.mod", "sdk/go.mod"} {
		cmd := exec.CommandContext(t.Context(), "go", "mod", "edit", "-json", file)
		cmd.Dir = root
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		var mod struct {
			Require []struct {
				Path     string
				Indirect bool
			}
			Replace []struct {
				New struct{ Path, Version string }
			}
			Tool []struct{ Path string }
		}
		if err := json.Unmarshal(out, &mod); err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		var direct []string
		for _, r := range mod.Require {
			if !r.Indirect {
				direct = append(direct, r.Path)
			}
		}
		for _, r := range mod.Replace {
			if r.New.Version != "" {
				direct = append(direct, r.New.Path)
			}
		}
		for _, name := range direct {
			if _, ok := used[name]; !ok {
				problems = append(problems, fmt.Sprintf("%s: %s is not in deps.allow; add the module, its context and a reason", file, name))
				continue
			}
			used[name] = true
		}
		for _, tool := range mod.Tool {
			problems = append(problems, fmt.Sprintf("%s: move the tool %s to tools/go.mod", file, tool.Path))
		}
	}
	for _, name := range slices.Sorted(maps.Keys(used)) {
		if !used[name] {
			problems = append(problems, fmt.Sprintf("deps.allow: no go.mod requires %s directly; remove the line", name))
		}
	}
	return problems
}
