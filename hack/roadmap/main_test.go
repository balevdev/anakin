// SPDX-FileCopyrightText: Boyan Balev and contributors
// SPDX-License-Identifier: Elastic-2.0

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const valid = `{"project": "P", "exportedAt": "2026-01-02", "issues": [
{"id": "X-1", "title": "a | b", "url": "https://x/1", "milestone": "M0", "context": "apps", "door": "one-way", "status": "Done"},
{"id": "X-2", "title": "c", "url": "https://x/2", "milestone": "M1", "context": "edge", "door": "two-way", "status": "Backlog"}]}`

func TestParseRejects(t *testing.T) {
	t.Parallel()
	tests := []struct{ name, old, replacement, want string }{
		{"no milestone", `"milestone": "M0"`, `"milestone": ""`, `"X-1") has an empty field`},
		{"unknown status", `"Backlog"`, `"Paused"`, `unknown status "Paused"`},
		{"duplicate issue", `"X-2"`, `"X-1"`, "appears twice"},
		{"unknown field", `"project"`, `"extra": 1, "project"`, "unknown field"},
		{"bad date", "2026-01-02", "yesterday", "exportedAt"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := parse([]byte(strings.Replace(valid, tt.old, tt.replacement, 1)))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("got error %v, want one with %q", err, tt.want)
			}
		})
	}
}

// TestRun changes the working directory, so it cannot run in parallel.
func TestRun(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll(filepath.Dir(source), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(source, []byte(valid), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run(true); err == nil {
		t.Fatal("check passed without rendered files")
	}
	if err := run(false); err != nil {
		t.Fatal(err)
	}
	if err := run(true); err != nil {
		t.Fatalf("check failed on fresh files: %v", err)
	}

	wantLine(t, "ROADMAP.md", `| [X-1](https://x/1) | a \| b | apps | one-way |`)
	wantLine(t, "PROGRESS.md", "| M0 | 0 | 0 | 0 | 0 | 1 | 0 | 0 |")
	wantLine(t, "PROGRESS.md", "| M1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |")

	if err := os.WriteFile("ROADMAP.md", []byte("edited\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run(true); err == nil || !strings.Contains(err.Error(), "ROADMAP.md differs") {
		t.Fatalf("got error %v, want drift in ROADMAP.md", err)
	}
}

func wantLine(t *testing.T, path, line string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), line+"\n") {
		t.Errorf("%s has no line %q:\n%s", path, line, got)
	}
}
