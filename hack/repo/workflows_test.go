// SPDX-FileCopyrightText: Boyan Balev and contributors
// SPDX-License-Identifier: Elastic-2.0

package repo

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const validWorkflow = `name: verify
on:
  pull_request:
permissions: {}
jobs:
  verify:
    runs-on: ubuntu-24.04
    permissions:
      contents: read
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
      - id: gate
        run: make verify
`

func TestWorkflowLinters(t *testing.T) {
	t.Parallel()
	const extra = ".github/workflows/extra.yml"
	const verify = ".github/workflows/verify.yml"
	change := func(old, replacement string) string {
		t.Helper()
		if !strings.Contains(validWorkflow, old) {
			t.Fatalf("the valid workflow has no %q", old)
		}
		return strings.Replace(validWorkflow, old, replacement, 1)
	}
	tests := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"valid", map[string]string{verify: validWorkflow}, nil},
		{"two valid files", map[string]string{verify: validWorkflow, extra: validWorkflow}, nil},
		{
			"A1 action pinned to a tag",
			map[string]string{verify: change("@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1", "@v7.0.1")},
			[]string{"unpinned-uses", "verify.yml"},
		},
		{
			"A2 pull_request_target",
			map[string]string{verify: change("pull_request:", "pull_request_target:")},
			[]string{"dangerous-triggers", "verify.yml"},
		},
		{
			"A2 pull_request_target in a second file",
			map[string]string{verify: validWorkflow, extra: change("pull_request:", "pull_request_target:")},
			[]string{"dangerous-triggers", "extra.yml"},
		},
		{
			"A3 no permissions block",
			map[string]string{
				verify: validWorkflow,
				extra: strings.NewReplacer("permissions: {}\n", "", "    permissions:\n      contents: read\n", "").
					Replace(validWorkflow),
			},
			[]string{"excessive-permissions", "extra.yml"},
		},
		{
			"A4 output that no step defines",
			map[string]string{verify: validWorkflow + "      - run: echo \"${{ steps.missing.outputs.value }}\"\n"},
			[]string{`property "missing" is not defined`, "verify.yml"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := copyRepo(t)
			if err := os.RemoveAll(filepath.Join(dir, ".github", "workflows")); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(filepath.Join(dir, ".git"), 0o750); err != nil {
				t.Fatal(err)
			}
			for path, src := range tt.files {
				writeFile(t, filepath.Join(dir, path), src)
			}
			out, ok := runMake(t, dir, nil, "check-workflows")
			if tt.want == nil {
				if !ok {
					t.Errorf("valid workflows were refused:\n%s", out)
				}
				return
			}
			requireRefusal(t, out, ok, tt.want...)
		})
	}
}

func TestWorkflowsGrantPermissionsPerJob(t *testing.T) {
	t.Parallel()
	none := regexp.MustCompile(`(?m)^permissions: \{\}$`)
	job := regexp.MustCompile(`(?m)^    runs-on: `)
	grant := regexp.MustCompile(`(?m)^    permissions:`)
	walkRepo(t, func(path string, src []byte) {
		if filepath.ToSlash(filepath.Dir(path)) != ".github/workflows" {
			return
		}
		if !none.Match(src) {
			t.Errorf("%s: set permissions: {} at the top level", path)
		}
		if jobs, grants := len(job.FindAll(src, -1)), len(grant.FindAll(src, -1)); jobs != grants {
			t.Errorf("%s: %d jobs but %d job permissions", path, jobs, grants)
		}
	})
}
