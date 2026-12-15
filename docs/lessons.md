# Lessons

Each line is a defect that review or a check caught, and what now prevents it. When a mistake happens twice, the same pull request adds a lint rule, a script or an AGENTS.md line against it.

- golangci-lint shows one finding per line by default, so another linter hid depguard. `uniq-by-line: false` in `.golangci.yml`; `hack/repo` fails without it.
- A space in `//nolint: depguard` got past the pattern that bans it. `hack/repo` reads comments the way golangci-lint does, and its table of spellings runs against the real linter.
- `generated: strict` let a "Code generated" header hide a forbidden import. `generated: disable` in `.golangci.yml`; `hack/repo` fails without it.
- Tests that run git inherited `GIT_DIR` from a hook or `git rebase --exec` and committed to the caller's repository. `TestRun` in `hack/commits` removes every `GIT_` variable and fails if git writes to `GIT_DIR`.
