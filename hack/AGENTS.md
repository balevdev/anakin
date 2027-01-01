# hack

Checks of the repository itself. `make verify` runs all of them.

- `repo/`: tests for the import boundaries, licence headers, AGENTS.md files and workflows. `testdata/boundaries` is a module with two forbidden imports; the linter must report exactly those.
- `commits/`: checks commit subjects and sign-offs.
- `licences.sh`: compares the licences of every shipped package with `licences.allow`.
- `sbom.sh`: writes the SBOMs for `make images`.
- `roadmap/`: renders ROADMAP.md and PROGRESS.md.

A new check goes here only if no linter can do it, and it must run inside `make verify`.

## The Makefile

- It must work with GNU Make 3.81, which macOS ships.
- `GOTOOLCHAIN` comes from `go.mod`, so an older or newer local Go builds the same.
- The steps that `verify` depends on are not further gates.
- actionlint runs without shellcheck and pyflakes, so its findings do not depend on what is installed.
- `check-build` and `check-modules` set `GOWORK=off`, because `go.work` can hide a module that does not build alone.

## The linter configuration

- Every finding fails the build. Fix the code or remove the rule in `.golangci.yml`; never downgrade a rule to a warning.
- depguard entries are plain prefixes: end them with `/`, or with `$` for one exact package.
- `generated: disable` keeps a "Code generated" header from hiding a forbidden import. `uniq-by-line: false` keeps another linter from hiding depguard.
- revive does not ask for comments on packages and exported names. Source files carry no explanatory comments; a fact that is still needed goes into the AGENTS.md of its directory.
- gosec skips G204 and G304 in tests: they run fixed commands and read fixed files.

## The allowlists

- `deps.allow` in the root: one line per direct dependency of `go.mod`, `api/go.mod` and `sdk/go.mod`, as `module context reason`. The contexts are the commit scopes. A module that two of them require has one line. A `replace` by another module counts as a direct dependency, and a `tool` line belongs in `tools/go.mod`.
- `licences.allow` in the root: one SPDX identifier per line, for every package that ships, transitive ones included, on each platform we build for. No copyleft licence, because the product ships under the Elastic License 2.0. Tools in `tools/` do not ship and are not checked.
- `licences.sh` gives identify_license every LICENSE, LICENCE, UNLICENSE and COPYING file from the package up to the root of its module. Each package needs one, and every file must be allowed. go-licenses is not used, because it judges only the first file it finds. The check also refuses a module whose `LICENSE.docs` is not on the list. Terms in a file with another name or in a source header are not seen, and neither is a sentence that no known licence has below an allowed text: read the licence of each new dependency.
- `artifacts.allow` in the root: one line per release binary, as `name maximum` with the size in bytes. The names are public, see [ADR 0003](../docs/adr/0003-artifact-names.md). A binary that outgrows its maximum needs a reviewed change of its line.

## The binaries

- `make dist` overwrites its ten files and deletes nothing. `check-dist` refuses any other file in `dist/`, except below `images/` and `sbom/`.
- The same commit gives the same bytes on every machine and path: `BUILD_ENV` fixes the build settings and `GOENV=off` ignores what `go env -w` saved, so a module proxy must be set in the environment. `TestDist` builds with hostile settings. No build time goes in. Go stamps the version from the tag, so a changed tree ends in `+dirty`, except for files that `.gitignore` or `.git/info/exclude` hide, and a commit without a tag gets a `v0.0.0-<time>-<commit>` version.

## The images and SBOMs

- `make images` needs the network and `jq`, so `verify` does not run it; `nightly` does. It pushes nothing. `make run-images` pushes the images to the registry at 127.0.0.1:5001 only, checks that they keep their digest, and starts each one for the architecture of the machine; `repo/testdata/uid` prints the user inside it. The images are OCI layouts in `dist/images/`, the SBOMs are in `dist/sbom/`.
- `sbom.sh` replaces what syft makes different on each run: the time becomes the time of the commit, the SPDX namespace comes from the digest of the content, and the optional CycloneDX serial number goes. sbom-utility then validates each file.
- `nightly` builds the binaries, images and SBOMs on Linux, then again on macOS, and every file must have the same checksum. Its registry is a service that ends with the job.
- `repo/images_test.go` has the build tag `images` and reads the result: both platforms, a user that is not root, the pinned base, and the same binary as in `dist/`.
- `licences.allow` covers Go modules. The Debian packages of the distroless base are in the image SBOMs, but no check reads their licences.

## The update policy

- `renovate.json`, `pnpm-workspace.yaml` and `deny.toml` wait three days for a release, merge nothing automatically and allow the licences of `licences.allow`. `repo/updates_test.go` and `repo/licences_test.go` compare the files.
- pnpm counts the waiting time in minutes, Renovate takes a number and a unit.
- The last package rule of `renovate.json` must stay last: it overrides the rules of every preset.
- `configMigration` is off because Renovate writes those commits with the scope `config`, which `commits/` refuses.
- Renovate holds back an update without a release time. The distroless base image has none, so a person approves that update on the dependency dashboard.
- GAL-14 and GAL-17 add the checks that run pnpm and cargo-deny.

## What the checks cannot see

- depguard sees direct imports only. The kernel is limited to the standard library and `api/` so that little can leak through it.
- Files behind a build tag that is not active, such as `//go:build windows` on Linux, are not linted.
- Required checks are set on GitHub, outside the repository.

## The workflows

`verify.yml` runs the two gates. `nightly.yml` runs what needs the network or can fail without a change here: a new advisory must not block an unrelated merge.

- `make vuln` scans the packages in `testdata/vuln` first: `unused` must pass and `called` must be reported, so a scanner that finds nothing fails. Then it scans the three product modules for each system and architecture we build for, with the pinned Go first in `PATH`, because govulncheck asks that `go` for the language version.
- GitHub turns off the schedule of a public repository after 60 days without activity, and nobody is told. Start `nightly` by hand before a release.

The commit check needs the branch itself, not the merge commit, and its full history. `timeout-minutes: 10` is the time budget for `make verify`. Only the verify job fills the Go cache: a job that finishes earlier would save an almost empty cache under the same key.

actionlint and zizmor check every workflow. `TestWorkflows` checks what they cannot: pull requests run only the two gates, and a pinned action names its version.

## The tests

- A test that runs git or make removes the `GIT_*` and `MAKE*` variables of its caller.
- `silencesDepguard` reads comments the way golangci-lint does in `pkg/result/processors/nolint_filter.go`.
