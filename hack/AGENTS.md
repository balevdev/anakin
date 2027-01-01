# hack

Checks of the repository itself. `make verify` runs all of them.

- `repo/`: tests for the import boundaries, licence headers, AGENTS.md files and workflows. `testdata/boundaries` is a module with two forbidden imports; the linter must report exactly those.
- `commits/`: checks commit subjects and sign-offs.
- `roadmap/`: renders ROADMAP.md and PROGRESS.md.

A new check goes here only if no linter can do it, and it must run inside `make verify`.

## The Makefile

- actionlint runs without shellcheck and pyflakes, so its findings do not depend on what is installed.

## The workflows

Only the verify job fills the Go cache: a job that finishes earlier would save an almost empty cache under the same key.

actionlint and zizmor check every workflow. `TestWorkflows` checks what they cannot: pull requests run only the two gates, and a pinned action names its version.
