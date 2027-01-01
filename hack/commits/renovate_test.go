// SPDX-FileCopyrightText: Boyan Balev and contributors
// SPDX-License-Identifier: Elastic-2.0

package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type renovateConfig struct {
	SemanticCommits     string
	SemanticCommitScope *string
	CommitBody          string
	GitAuthor           string
	ConfigMigration     *bool
	PackageRules        []struct{ SemanticCommitScope *string }
}

func renovateCommits(src []byte) ([]commit, error) {
	var config renovateConfig
	if err := json.Unmarshal(src, &config); err != nil {
		return nil, err
	}
	_, address, ok := strings.Cut(config.GitAuthor, " <")
	if !ok {
		return nil, errors.New("gitAuthor is not Name <email>")
	}
	scope := "deps"
	if config.SemanticCommitScope != nil {
		scope = *config.SemanticCommitScope
	}
	for _, rule := range config.PackageRules {
		if rule.SemanticCommitScope != nil {
			scope = *rule.SemanticCommitScope
		}
	}
	prefixes := []string{"chore(" + scope + "): ", "fix(" + scope + "): "}
	if config.SemanticCommits != "enabled" {
		prefixes = []string{""}
	}
	if config.ConfigMigration == nil || *config.ConfigMigration {
		prefixes = append(prefixes, "chore(config): ")
	}
	body := strings.NewReplacer("{{{gitAuthor}}}", config.GitAuthor, "{{gitAuthor}}", config.GitAuthor).Replace(config.CommitBody)
	var commits []commit
	for _, prefix := range prefixes {
		commits = append(commits, commit{
			hash: "renovate", email: strings.TrimSuffix(address, ">"),
			message: prefix + "update dependency example to v1.2.3\n\n" + body + "\n",
		})
	}
	return commits, nil
}

func TestRenovateCommits(t *testing.T) {
	t.Parallel()
	const valid = `{"semanticCommits": "enabled", "configMigration": false, "gitAuthor": "Bot <bot@example.com>",
		"commitBody": "Signed-off-by: {{{gitAuthor}}}", "packageRules": [{"semanticCommitScope": "platform"}]}`
	tests := []struct{ name, old, replacement, want string }{
		{"valid", "", "", ""},
		{"fixed sign-off", "{{{gitAuthor}}}", "Bot <bot@example.com>", ""},
		{"default scope", `"semanticCommitScope": "platform"`, "", `scope "deps"`},
		{"no semantic commits", `"semanticCommits": "enabled", `, "", "not type(context)"},
		{"config migration", `"configMigration": false, `, "", `scope "config"`},
		{"no sign-off", "Signed-off-by: {{{gitAuthor}}}", "", "Signed-off-by"},
		{"sign-off by someone else", "{{{gitAuthor}}}", "Ada <ada@example.com>", "Signed-off-by"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			problems := renovateProblems(t, []byte(strings.Replace(valid, tt.old, tt.replacement, 1)), []string{"platform"})
			if tt.want == "" && len(problems) > 0 || !strings.Contains(strings.Join(problems, "\n"), tt.want) {
				t.Errorf("got problems %q, want %q", problems, tt.want)
			}
		})
	}
}

func TestRenovateConfigWritesValidCommits(t *testing.T) {
	t.Parallel()
	root := filepath.Join("..", "..")
	src, err := os.ReadFile(filepath.Join(root, "renovate.json"))
	if err != nil {
		t.Fatal(err)
	}
	scopes, err := loadScopes(filepath.Join(root, "internal"))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range renovateProblems(t, src, scopes) {
		t.Error(p)
	}
}

func renovateProblems(t *testing.T, src []byte, scopes []string) []string {
	t.Helper()
	commits, err := renovateCommits(src)
	if err != nil {
		t.Fatal(err)
	}
	var problems []string
	for _, c := range commits {
		problems = append(problems, check(c, scopes)...)
	}
	return problems
}
