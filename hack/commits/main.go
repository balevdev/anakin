// SPDX-FileCopyrightText: Boyan Balev and contributors
// SPDX-License-Identifier: Elastic-2.0

// Command commits checks the subject and the DCO sign-off of every commit that
// is not on origin/main. Without origin/main it checks all of HEAD.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
)

var (
	subjectFormat = regexp.MustCompile(`^(?:build|chore|ci|docs|feat|fix|perf|refactor|revert|test)\(([a-z]+)\)!?: \S`)
	signOffFormat = regexp.MustCompile(`(?m)^Signed-off-by: \S.* <([^<>]+)>\s*$`)
)

type commit struct {
	hash, email, message string
}

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "commits:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	scopes, err := loadScopes("internal")
	if err != nil {
		return err
	}
	commits, err := loadCommits(ctx)
	if err != nil {
		return err
	}
	var problems []error
	for _, c := range commits {
		for _, p := range check(c, scopes) {
			problems = append(problems, fmt.Errorf("%.12s: %s", c.hash, p))
		}
	}
	if len(problems) > 0 {
		return errors.Join(problems...)
	}
	fmt.Println(len(commits), "commits checked")
	return nil
}

// loadScopes returns the directories under internal/ plus platform, which
// covers everything no single context owns, the kernel included.
func loadScopes(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("list contexts: %w", err)
	}
	scopes := []string{"platform"}
	for _, e := range entries {
		if e.IsDir() && e.Name() != "kernel" {
			scopes = append(scopes, e.Name())
		}
	}
	return scopes, nil
}

// loadCommits skips merge commits: GitHub writes them without a sign-off.
func loadCommits(ctx context.Context) ([]commit, error) {
	shallow, err := git(ctx, "rev-parse", "--is-shallow-repository")
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(shallow) != "false" {
		return nil, errors.New("shallow clone hides commits; run git fetch --unshallow")
	}
	hasHead, err := refExists(ctx, "HEAD")
	if err != nil || !hasHead {
		return nil, err
	}
	hasMain, err := refExists(ctx, "refs/remotes/origin/main")
	if err != nil {
		return nil, err
	}
	revisions := "HEAD"
	if hasMain {
		revisions = "refs/remotes/origin/main..HEAD"
	}
	log, err := git(ctx, "log", "-z", "--no-merges", "--format=%H%n%ae%n%B", revisions)
	if err != nil {
		return nil, err
	}
	return parseLog(log)
}

func parseLog(log string) ([]commit, error) {
	var commits []commit
	for record := range strings.SplitSeq(log, "\x00") {
		if record == "" {
			continue
		}
		fields := strings.SplitN(record, "\n", 3)
		if len(fields) != 3 {
			return nil, fmt.Errorf("unexpected git log record %q", record)
		}
		commits = append(commits, commit{hash: fields[0], email: fields[1], message: fields[2]})
	}
	return commits, nil
}

func check(c commit, scopes []string) []string {
	var problems []string
	subject, _, _ := strings.Cut(c.message, "\n")
	match := subjectFormat.FindStringSubmatch(subject)
	switch {
	case match == nil:
		problems = append(problems, fmt.Sprintf("subject %q is not type(context): summary", subject))
	case !slices.Contains(scopes, match[1]):
		problems = append(problems, fmt.Sprintf("scope %q is not one of %s", match[1], strings.Join(scopes, ", ")))
	}
	signed := slices.ContainsFunc(signOffFormat.FindAllStringSubmatch(c.message, -1), func(m []string) bool {
		return strings.EqualFold(m[1], c.email)
	})
	if !signed {
		problems = append(problems, "no Signed-off-by line with the author's email; use git commit -s")
	}
	return problems
}

// refExists separates a missing ref (exit code 1) from a git failure.
func refExists(ctx context.Context, ref string) (bool, error) {
	_, err := git(ctx, "rev-parse", "--verify", "--quiet", ref)
	if exit := (*exec.ExitError)(nil); errors.As(err, &exit) && exit.ExitCode() == 1 {
		return false, nil
	}
	return err == nil, err
}

func git(ctx context.Context, args ...string) (string, error) {
	var stderr strings.Builder
	cmd := exec.CommandContext(ctx, "git", args...) //nolint:gosec // every argument is a constant in this file
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}
