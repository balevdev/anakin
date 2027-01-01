// SPDX-FileCopyrightText: Boyan Balev and contributors
// SPDX-License-Identifier: Elastic-2.0

package repo

import (
	"debug/buildinfo"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func artifactNames() []string {
	var names []string
	for _, arch := range []string{"amd64", "arm64"} {
		names = append(names, "anakin-darwin-"+arch, "anakin-linux-"+arch, "anakin-windows-"+arch+".exe",
			"anakind-linux-"+arch, "anakin-agent-linux-"+arch)
	}
	slices.Sort(names)
	return names
}

func TestArtifactList(t *testing.T) {
	t.Parallel()
	src, err := os.ReadFile(filepath.Join(repoRoot(t), "artifacts.allow"))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for line := range strings.Lines(string(src)) {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			t.Fatalf("artifacts.allow: %q is not a name and a maximum size", line)
		}
		if limit, err := strconv.ParseInt(fields[1], 10, 64); err != nil || limit <= 0 {
			t.Errorf("artifacts.allow: %q has no maximum size in bytes", line)
		}
		names = append(names, fields[0])
	}
	slices.Sort(names)
	if !slices.Equal(names, artifactNames()) {
		t.Errorf("got artifacts %q, want %q", names, artifactNames())
	}
}

func TestDistCheck(t *testing.T) {
	t.Parallel()
	const limit = 20
	remove := func(t *testing.T, path string) {
		t.Helper()
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
	tests := []struct {
		name   string
		change func(t *testing.T, dir string)
		want   []string
	}{
		{"exact set", func(*testing.T, string) {}, nil},
		{"at the limit", func(t *testing.T, dir string) {
			t.Helper()
			writeFile(t, filepath.Join(dir, "dist/anakin-linux-amd64"), strings.Repeat("x", limit))
		}, nil},
		{"D3 missing", func(t *testing.T, dir string) {
			t.Helper()
			remove(t, filepath.Join(dir, "dist/anakind-linux-arm64"))
		}, []string{"anakind-linux-arm64"}},
		{"D3 extra", func(t *testing.T, dir string) {
			t.Helper()
			writeFile(t, filepath.Join(dir, "dist/anakind-darwin-arm64"), "x")
		}, []string{"anakind-darwin-arm64"}},
		{"D3 hidden", func(t *testing.T, dir string) {
			t.Helper()
			writeFile(t, filepath.Join(dir, "dist/.anakin-old"), "x")
		}, []string{".anakin-old"}},
		{"D3 in a directory", func(t *testing.T, dir string) {
			t.Helper()
			writeFile(t, filepath.Join(dir, "dist/release/anakin-linux-amd64"), "x")
		}, []string{"release/anakin-linux-amd64"}},
		{"images and SBOMs", func(t *testing.T, dir string) {
			t.Helper()
			writeFile(t, filepath.Join(dir, "dist/images/anakind/index.json"), "x")
			writeFile(t, filepath.Join(dir, "dist/sbom/anakind-linux-amd64.cdx.json"), "x")
		}, nil},
		{"D3 renamed", func(t *testing.T, dir string) {
			t.Helper()
			remove(t, filepath.Join(dir, "dist/anakin-windows-amd64.exe"))
			writeFile(t, filepath.Join(dir, "dist/anakin-windows-amd64"), "x")
		}, []string{"anakin-windows-amd64"}},
		{"D3 no checksum file", func(t *testing.T, dir string) {
			t.Helper()
			remove(t, filepath.Join(dir, "dist/SHA256SUMS"))
		}, []string{"SHA256SUMS"}},
		{"D4 over the maximum", func(t *testing.T, dir string) {
			t.Helper()
			writeFile(t, filepath.Join(dir, "dist/anakin-linux-amd64"), strings.Repeat("x", limit+1))
		}, []string{"anakin-linux-amd64", "21", "20"}},
		{"D4 no maximum", func(t *testing.T, dir string) {
			t.Helper()
			writeFile(t, filepath.Join(dir, "artifacts.allow"), strings.Join(artifactNames(), "\n")+"\n")
		}, []string{"artifacts.allow"}},
		{"D4 no list", func(t *testing.T, dir string) {
			t.Helper()
			writeFile(t, filepath.Join(dir, "artifacts.allow"), "")
			remove(t, filepath.Join(dir, "artifacts.allow"))
		}, []string{"artifacts.allow"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := copyRepo(t)
			var list strings.Builder
			for _, name := range artifactNames() {
				fmt.Fprintf(&list, "%s %d\n", name, limit)
				writeFile(t, filepath.Join(dir, "dist", name), "x")
			}
			writeFile(t, filepath.Join(dir, "dist", "SHA256SUMS"), "x")
			writeFile(t, filepath.Join(dir, "artifacts.allow"), list.String())
			tt.change(t, dir)
			out, ok := runMake(t, dir, nil, "-o", "dist", "check-dist")
			if tt.want == nil {
				if !ok {
					t.Errorf("a valid dist/ was refused:\n%s", out)
				}
				return
			}
			requireRefusal(t, out, ok, tt.want...)
		})
	}
}

func TestDist(t *testing.T) {
	t.Parallel()
	git := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), "git", append([]string{
			"-c", "user.name=Ada", "-c", "user.email=ada@example.com",
		}, args...)...)
		cmd.Dir = dir
		cmd.Env = append(cleanEnv(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %q: %v\n%s", args, err, out)
		}
	}
	build := func(dir, versionPattern string, env ...string) string {
		t.Helper()
		if out, ok := runMake(t, dir, env, "dist"); !ok {
			t.Fatalf("make dist failed:\n%s", out)
		}
		entries, err := os.ReadDir(filepath.Join(dir, "dist"))
		if err != nil {
			t.Fatal(err)
		}
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		if want := append([]string{"SHA256SUMS"}, artifactNames()...); !slices.Equal(names, want) {
			t.Fatalf("D1: dist/ has %q, want %q", names, want)
		}
		for _, name := range artifactNames() {
			info, err := buildinfo.ReadFile(filepath.Join(dir, "dist", name))
			if err != nil {
				t.Fatal(err)
			}
			if !regexp.MustCompile(versionPattern).MatchString(info.Main.Version) {
				t.Errorf("D5: %s has version %q, want %s", name, info.Main.Version, versionPattern)
			}
			settings := map[string]string{}
			for _, s := range info.Settings {
				settings[s.Key] = s.Value
			}
			if settings["CGO_ENABLED"] != "0" || settings["-trimpath"] != "true" || settings["vcs.revision"] == "" {
				t.Errorf("D1: %s has build settings %v", name, settings)
			}
		}
		sums, err := os.ReadFile(filepath.Join(dir, "dist", "SHA256SUMS"))
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Count(string(sums), "\n"); got != len(artifactNames()) {
			t.Errorf("D1: SHA256SUMS has %d lines, want %d", got, len(artifactNames()))
		}
		return string(sums)
	}

	first := copyRepo(t)
	git(first, "init", "-q")
	git(first, "add", "-A")
	git(first, "commit", "-q", "-m", "one")
	git(first, "tag", "v0.1.0")
	released := build(first, `^v0\.1\.0$`)

	second := filepath.Join(t.TempDir(), "another", "path")
	git(first, "clone", "-q", first, second)
	userEnv := filepath.Join(t.TempDir(), "env")
	writeFile(t, userEnv, "GOEXPERIMENT=arenas\n")
	hostile := []string{
		"GOFLAGS=-ldflags=-s", "GOAMD64=v3", "GOARM64=v9.0", "GOEXPERIMENT=arenas", "GOFIPS140=latest", "GO111MODULE=off",
		"GO_EXTLINK_ENABLED=0", "GOENV=" + userEnv, "CDPATH=.",
	}
	if got := build(second, `^v0\.1\.0$`, hostile...); got != released {
		t.Errorf("D2: two clean clones differ:\n%s\n%s", released, got)
	}
	git(second, "commit", "-q", "--allow-empty", "-m", "two")
	writeFile(t, filepath.Join(second, "untracked.txt"), "x")
	build(second, `^v0\.1\.1-0\.\d{14}-[0-9a-f]{12}\+dirty$`,
		"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=status.showUntrackedFiles", "GIT_CONFIG_VALUE_0=no")
}
