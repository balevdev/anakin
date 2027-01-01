// SPDX-FileCopyrightText: Boyan Balev and contributors
// SPDX-License-Identifier: Elastic-2.0

package repo

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestVerifyRunsTheSupplyChainChecks(t *testing.T) {
	t.Parallel()
	src, err := os.ReadFile(filepath.Join(repoRoot(t), "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	line := regexp.MustCompile(`(?m)^verify:([^#\n]*)`).FindSubmatch(src)
	if line == nil {
		t.Fatal("Makefile has no verify target on one line")
	}
	steps := strings.Fields(string(line[1]))
	for _, step := range []string{"check-workflows", "check-licences", "check-dist"} {
		if !slices.Contains(steps, step) {
			t.Errorf("make verify does not run %s", step)
		}
	}
}

func copyRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	walkRepo(t, func(path string, src []byte) {
		if path != ".git" {
			writeFile(t, filepath.Join(dir, path), string(src))
		}
	})
	if err := os.Symlink(filepath.Join(repoRoot(t), "bin"), filepath.Join(dir, "bin")); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestCopyRepoLeavesGitBehind(t *testing.T) {
	t.Parallel()
	if _, err := os.Lstat(filepath.Join(copyRepo(t), ".git")); !os.IsNotExist(err) {
		t.Errorf("the copy has .git, so git in the copy would write to this repository: %v", err)
	}
}

func cleanEnv() []string {
	return slices.DeleteFunc(os.Environ(), func(v string) bool {
		return strings.HasPrefix(v, "MAKE") || strings.HasPrefix(v, "MFLAGS=") || strings.HasPrefix(v, "GIT_")
	})
}

func runMake(t *testing.T, dir string, env []string, args ...string) (string, bool) {
	t.Helper()
	tools, err := os.ReadDir(filepath.Join(repoRoot(t), "bin"))
	if err != nil {
		t.Fatalf("no built tools, run make tools: %v", err)
	}
	for _, tool := range tools {
		args = append(args, "-o", "bin/"+tool.Name())
	}
	cmd := exec.CommandContext(t.Context(), "make", args...)
	cmd.Dir = dir
	cmd.Env = append(cleanEnv(), "GOPROXY=http://127.0.0.1:1", "HTTPS_PROXY=http://127.0.0.1:1", "HTTP_PROXY=http://127.0.0.1:1")
	cmd.Env = append(cmd.Env, env...)
	out, err := cmd.CombinedOutput()
	if cmd.ProcessState == nil {
		t.Fatalf("make did not run: %v", err)
	}
	return string(out), err == nil
}

func requireRefusal(t *testing.T, out string, ok bool, want ...string) {
	t.Helper()
	if ok {
		t.Errorf("make passed, want a failure that names %q", want)
	}
	for _, w := range want {
		if !strings.Contains(out, w) {
			t.Errorf("the output does not name %q:\n%s", w, out)
		}
	}
}
