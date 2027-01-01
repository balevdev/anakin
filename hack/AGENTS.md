# hack

Checks of the repository itself. `make verify` runs all of them.

- `repo/`: tests for the import boundaries, licence headers, AGENTS.md files and workflows. `testdata/boundaries` is a module with two forbidden imports; the linter must report exactly those.
- `commits/`: checks commit subjects and sign-offs.
- `licences.sh`: compares the licences of every shipped package with `licences.allow`.
- `roadmap/`: renders ROADMAP.md and PROGRESS.md.

A new check goes here only if no linter can do it, and it must run inside `make verify`.

## The Makefile

- `GOTOOLCHAIN` comes from `go.mod`, so an older or newer local Go builds the same.
- actionlint runs without shellcheck and pyflakes, so its findings do not depend on what is installed.

## The allowlists

- `deps.allow` in the root: one line per direct dependency of `go.mod`, `api/go.mod` and `sdk/go.mod`, as `module context reason`. The contexts are the commit scopes. A module that two of them require has one line. A `replace` by another module counts as a direct dependency, and a `tool` line belongs in `tools/go.mod`.
- `licences.allow` in the root: one SPDX identifier per line, for every package that ships, transitive ones included, on each platform we build for. No copyleft licence, because the product ships under the Elastic License 2.0. Tools in `tools/` do not ship and are not checked.
- `licences.sh` gives identify_license every LICENSE, LICENCE, UNLICENSE and COPYING file from the package up to the root of its module. Each package needs one, and every file must be allowed. go-licenses is not used, because it judges only the first file it finds. The check also refuses a module whose `LICENSE.docs` is not on the list. Terms in a file with another name or in a source header are not seen, and neither is a sentence that no known licence has below an allowed text: read the licence of each new dependency.

## The update policy

- `renovate.json`, `pnpm-workspace.yaml` and `deny.toml` wait three days for a release, merge nothing automatically and allow the licences of `licences.allow`. `repo/updates_test.go` and `repo/licences_test.go` compare the files.
- pnpm counts the waiting time in minutes, Renovate takes a number and a unit.
- The last package rule of `renovate.json` must stay last: it overrides the rules of every preset.
- `configMigration` is off because Renovate writes those commits with the scope `config`, which `commits/` refuses.
- Renovate holds back an update without a release time. A person approves that update on the dependency dashboard.
- GAL-14 and GAL-17 add the checks that run pnpm and cargo-deny.

## The workflows

`verify.yml` runs the two gates. `nightly.yml` runs what needs the network or can fail without a change here: a new advisory must not block an unrelated merge.

- `make vuln` scans the packages in `testdata/vuln` first: `unused` must pass and `called` must be reported, so a scanner that finds nothing fails. Then it scans the three product modules for each system and architecture we build for, with the pinned Go first in `PATH`, because govulncheck asks that `go` for the language version.
- GitHub turns off the schedule of a public repository after 60 days without activity, and nobody is told. Start `nightly` by hand before a release.

Only the verify job fills the Go cache: a job that finishes earlier would save an almost empty cache under the same key.

actionlint and zizmor check every workflow. `TestWorkflows` checks what they cannot: pull requests run only the two gates, and a pinned action names its version.
