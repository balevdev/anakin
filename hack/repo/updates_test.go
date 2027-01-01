// SPDX-FileCopyrightText: Boyan Balev and contributors
// SPDX-License-Identifier: Elastic-2.0

package repo

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestUpdatePolicy(t *testing.T) {
	t.Parallel()
	read := func(path string) string {
		t.Helper()
		src, err := os.ReadFile(filepath.Join(repoRoot(t), path))
		if err != nil {
			t.Error(err)
		}
		return string(src)
	}
	renovate, pnpm := read("renovate.json"), read("pnpm-workspace.yaml")
	if t.Failed() {
		return
	}
	for _, p := range append(releaseAgeProblems(renovate, pnpm), automergeProblems(renovate)...) {
		t.Error(p)
	}
}

func TestReleaseAgeProblems(t *testing.T) {
	t.Parallel()
	const pnpm = "minimumReleaseAge: 4320\n"
	rule := func(age string) string {
		return `{"packageRules": [{"matchPackageNames": ["*"], "minimumReleaseAge": "` + age + `"}]}`
	}
	tests := []struct {
		name, renovate, pnpm string
		want                 []string
	}{
		{"equal", rule("3 days"), pnpm, nil},
		{"equal in hours", rule("72 hours"), pnpm, nil},
		{"C1 different number", rule("4 days"), pnpm, []string{"renovate.json", "pnpm-workspace.yaml"}},
		{"C1 different unit", rule("3 days"), "minimumReleaseAge: 3\n", []string{"renovate.json", "pnpm-workspace.yaml"}},
		{"C1 hours for days", rule("3 hours"), pnpm, []string{"renovate.json", "pnpm-workspace.yaml"}},
		{"C1 unknown unit", rule("3 moons"), pnpm, []string{"3 moons"}},
		{"C1 no unit", rule("4320"), pnpm, []string{"4320"}},
		{
			"C1 second value differs",
			`{"vulnerabilityAlerts": {"minimumReleaseAge": "1 day"}, "packageRules": [{"minimumReleaseAge": "3 days"}]}`,
			pnpm,
			[]string{"renovate.json", "1 day"},
		},
		{"C2 missing in Renovate", `{"packageRules": []}`, pnpm, []string{"renovate.json", "minimumReleaseAge"}},
		{
			"C2 null in Renovate", `{"packageRules": [{"minimumReleaseAge": null}]}`, pnpm,
			[]string{"renovate.json", "minimumReleaseAge"},
		},
		{"C2 missing in pnpm", rule("3 days"), "frozenLockfile: true\n", []string{"pnpm-workspace.yaml", "minimumReleaseAge"}},
		{"C2 commented out in pnpm", rule("3 days"), "# minimumReleaseAge: 4320\n", []string{"pnpm-workspace.yaml"}},
		{"C2 other setting in pnpm", rule("3 days"), "minimumReleaseAgeStrict: true\n", []string{"pnpm-workspace.yaml"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			requireProblems(t, releaseAgeProblems(tt.renovate, tt.pnpm), tt.want)
		})
	}
}

func TestAutomergeProblems(t *testing.T) {
	t.Parallel()
	const last = `{"matchPackageNames": ["*"], "automerge": false}`
	tests := []struct {
		name, renovate string
		want           []string
	}{
		{"last rule refuses it", `{"packageRules": [{"groupName": "k8s"}, ` + last + `]}`, nil},
		{"C5 not refused", `{"packageRules": [{"matchPackageNames": ["*"]}]}`, []string{"automerge"}},
		{"C5 no rules", `{"automerge": false}`, []string{"automerge"}},
		{"C5 top level", `{"automerge": true, "packageRules": [` + last + `]}`, []string{"automerge"}},
		{"C5 nested", `{"lockFileMaintenance": {"automerge": true}, "packageRules": [` + last + `]}`, []string{"automerge"}},
		{"C5 preset", `{"extends": [":automergeMinor"], "packageRules": [` + last + `]}`, []string{":automergeMinor"}},
		{"C5 refused too early", `{"packageRules": [` + last + `, {"groupName": "k8s"}]}`, []string{"automerge"}},
		{
			"C5 refused for some packages",
			`{"packageRules": [{"matchPackageNames": ["k8s.io/*"], "automerge": false}]}`,
			[]string{"automerge"},
		},
		{
			"C5 refused for one manager",
			`{"packageRules": [{"matchPackageNames": ["*"], "matchManagers": ["gomod"], "automerge": false}]}`,
			[]string{"automerge"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			requireProblems(t, automergeProblems(tt.renovate), tt.want)
		})
	}
}

func TestToolchainsAgree(t *testing.T) {
	t.Parallel()
	toolchain := regexp.MustCompile(`(?m)^toolchain (\S+)$`)
	versions := map[string]string{}
	for _, path := range []string{"go.work", "go.mod", "api/go.mod", "sdk/go.mod", "tools/go.mod"} {
		src, err := os.ReadFile(filepath.Join(repoRoot(t), path))
		if err != nil {
			t.Fatal(err)
		}
		m := toolchain.FindSubmatch(src)
		if m == nil {
			t.Fatalf("%s has no toolchain line", path)
		}
		versions[path] = string(m[1])
	}
	for path, version := range versions {
		if version != versions["go.mod"] {
			t.Errorf("%s has toolchain %s, go.mod has %s", path, version, versions["go.mod"])
		}
	}
}

func releaseAgeProblems(renovate, pnpm string) []string {
	config, last, err := parseRenovate(renovate)
	if err != nil {
		return []string{err.Error()}
	}
	settings := regexp.MustCompile(`(?m)^minimumReleaseAge: (\d+)$`).FindAllStringSubmatch(pnpm, -1)
	if len(settings) != 1 {
		return []string{fmt.Sprintf("pnpm-workspace.yaml: want one minimumReleaseAge in minutes, got %d", len(settings))}
	}
	var problems []string
	if last["minimumReleaseAge"] == nil {
		problems = append(problems, "renovate.json: the last package rule has no minimumReleaseAge")
	}
	units := map[string]int{"minute": 1, "hour": 60, "day": 24 * 60, "week": 7 * 24 * 60}
	age := regexp.MustCompile(`^(\d{1,6}) (minute|hour|day|week)s?$`)
	visitKey(config, "minimumReleaseAge", func(value any) {
		m := age.FindStringSubmatch(fmt.Sprint(value))
		if m == nil {
			problems = append(problems, fmt.Sprintf("renovate.json: minimumReleaseAge %v is not a number and a unit, such as 3 days", value))
			return
		}
		count, _ := strconv.Atoi(m[1])
		if minutes := strconv.Itoa(count * units[m[2]]); minutes != settings[0][1] {
			problems = append(problems, fmt.Sprintf("renovate.json waits %v (%s minutes), pnpm-workspace.yaml waits %s minutes",
				value, minutes, settings[0][1]))
		}
	})
	return problems
}

func automergeProblems(renovate string) []string {
	config, last, err := parseRenovate(renovate)
	if err != nil {
		return []string{err.Error()}
	}
	var problems []string
	visitKey(config, "automerge", func(value any) {
		if value != false {
			problems = append(problems, fmt.Sprintf("renovate.json: automerge is %v, want false", value))
		}
	})
	visitKey(config, "extends", func(value any) {
		if strings.Contains(strings.ToLower(fmt.Sprint(value)), "automerge") {
			problems = append(problems, fmt.Sprintf("renovate.json: extends %v turns on automerge", value))
		}
	})
	everything := last["automerge"] == false
	for key, value := range last {
		if strings.HasPrefix(key, "match") {
			everything = everything && key == "matchPackageNames" && reflect.DeepEqual(value, []any{"*"})
		}
	}
	if !everything {
		problems = append(problems, "renovate.json: the last package rule does not set automerge to false for every package")
	}
	return problems
}

func parseRenovate(src string) (config, last map[string]any, err error) {
	if err := json.Unmarshal([]byte(src), &config); err != nil {
		return nil, nil, fmt.Errorf("renovate.json: %w", err)
	}
	if rules, ok := config["packageRules"].([]any); ok && len(rules) > 0 {
		last, _ = rules[len(rules)-1].(map[string]any)
	}
	return config, last, nil
}

func visitKey(node any, key string, visit func(value any)) {
	switch node := node.(type) {
	case map[string]any:
		for _, k := range slices.Sorted(maps.Keys(node)) {
			if k == key {
				visit(node[k])
			}
			visitKey(node[k], key, visit)
		}
	case []any:
		for _, child := range node {
			visitKey(child, key, visit)
		}
	}
}
