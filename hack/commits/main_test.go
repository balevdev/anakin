// SPDX-FileCopyrightText: Boyan Balev and contributors
// SPDX-License-Identifier: Elastic-2.0

package main

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const signOff = "\n\nSigned-off-by: Ada Lovelace <ada@example.com>\n"

func TestCheck(t *testing.T) {
	t.Parallel()
	scopes := []string{"platform", "apps", "fleet"}
	tests := []struct {
		name    string
		message string
		want    string // part of the only problem, empty when the commit is valid
	}{
		{"valid", "feat(apps): add releases" + signOff, ""},
		{"breaking change", "feat(apps)!: drop v1" + signOff, ""},
		{"sign-off after other trailers", "fix(fleet): retry\n\nRefs: GAL-7\nSigned-off-by: Ada <ADA@example.com>\n", ""},
		{"free text", "Add releases" + signOff, "not type(context)"},
		{"unknown type", "feature(apps): add releases" + signOff, "not type(context)"},
		{"no scope", "feat: add releases" + signOff, "not type(context)"},
		{"empty summary", "feat(apps): " + signOff, "not type(context)"},
		{"unknown scope", "feat(kernel): add clock" + signOff, `scope "kernel"`},
		{"no sign-off", "feat(apps): add releases\n", "Signed-off-by"},
		{"sign-off by someone else", "feat(apps): x\n\nSigned-off-by: Bob <bob@example.com>\n", "Signed-off-by"},
		{"sign-off inside a sentence", "feat(apps): x\n\nNo Signed-off-by: Ada <ada@example.com>\n", "Signed-off-by"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := check(commit{hash: "abc", email: "ada@example.com", message: tt.message}, scopes)
			if tt.want == "" {
				if len(got) != 0 {
					t.Fatalf("got problems %q, want none", got)
				}
				return
			}
			if len(got) != 1 || !strings.Contains(got[0], tt.want) {
				t.Fatalf("got problems %q, want one with %q", got, tt.want)
			}
		})
	}
}

// TestRun covers which commits are read. It changes the working directory, so
// it cannot run in parallel.
func TestRun(t *testing.T) {
	// Git sets GIT_DIR for hooks and rebase --exec. No git command below may follow it.
	caller := filepath.Join(t.TempDir(), "caller.git")
	t.Setenv("GIT_DIR", caller)
	t.Cleanup(func() {
		if _, err := os.Stat(caller); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("the tests wrote to the repository in GIT_DIR (stat: %v)", err)
		}
	})
	unsetGitEnv(t)

	work := func(t *testing.T) string {
		t.Helper()
		dir := t.TempDir()
		t.Chdir(dir)
		if err := os.MkdirAll(filepath.Join("internal", "apps"), 0o750); err != nil {
			t.Fatal(err)
		}
		runGit(t, "init", "--quiet", "--initial-branch=main")
		return dir
	}
	const good, bad = "feat(apps): good" + signOff, "bad"

	t.Run("no commits", func(t *testing.T) {
		work(t)
		wantRun(t, "")
	})
	t.Run("without origin/main all commits count", func(t *testing.T) {
		work(t)
		addCommit(t, bad)
		addCommit(t, good)
		wantRun(t, `subject "bad"`)
	})
	t.Run("commits on origin/main are skipped", func(t *testing.T) {
		work(t)
		addCommit(t, bad)
		runGit(t, "update-ref", "refs/remotes/origin/main", "HEAD")
		addCommit(t, good)
		wantRun(t, "")
		addCommit(t, "bad again")
		wantRun(t, `subject "bad again"`)
	})
	t.Run("merge commits are skipped", func(t *testing.T) {
		work(t)
		addCommit(t, good)
		runGit(t, "checkout", "--quiet", "-b", "side")
		addCommit(t, good)
		runGit(t, "checkout", "--quiet", "main")
		runGit(t, "merge", "--quiet", "--no-ff", "-m", "Merge side", "side")
		wantRun(t, "")
	})
	t.Run("shallow clone fails", func(t *testing.T) {
		source := work(t)
		addCommit(t, good)
		addCommit(t, good)
		clone := filepath.Join(t.TempDir(), "clone")
		runGit(t, "clone", "--quiet", "--depth=1", "file://"+source, clone)
		t.Chdir(clone)
		if err := os.MkdirAll("internal", 0o750); err != nil {
			t.Fatal(err)
		}
		wantRun(t, "shallow clone")
	})
}

// unsetGitEnv removes every GIT_ variable until the test ends, for runGit and
// for the code under test.
func unsetGitEnv(t *testing.T) {
	t.Helper()
	for _, v := range os.Environ() {
		name, value, _ := strings.Cut(v, "=")
		if !strings.HasPrefix(name, "GIT_") {
			continue
		}
		t.Setenv(name, value) // restores the variable when the test ends
		if err := os.Unsetenv(name); err != nil {
			t.Fatal(err)
		}
	}
}

func wantRun(t *testing.T, want string) {
	t.Helper()
	err := run(t.Context())
	if want == "" {
		if err != nil {
			t.Fatalf("run failed: %v", err)
		}
		return
	}
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("got error %v, want one with %q", err, want)
	}
}

func addCommit(t *testing.T, message string) {
	t.Helper()
	runGit(t, "commit", "--quiet", "--allow-empty", "-m", message)
}

// runGit ignores the developer's own git configuration.
func runGit(t *testing.T, args ...string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Env = append(os.Environ(),
		"GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=Ada Lovelace", "GIT_AUTHOR_EMAIL=ada@example.com",
		"GIT_COMMITTER_NAME=Ada Lovelace", "GIT_COMMITTER_EMAIL=ada@example.com")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}
