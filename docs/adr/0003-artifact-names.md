# 0003: Names of the release artifacts

Status: accepted
Date: 2027-01-01
Door: one-way

## Context

Install scripts, package managers and download links use the names of release files. After the first release a rename breaks all of them, and we do not know who they are.

## Decision

A release has ten raw binaries named `<command>-<os>-<arch>`, with `.exe` at the end on Windows, and the file `SHA256SUMS`:

- `anakin` for `darwin`, `linux` and `windows`,
- `anakind` and `anakin-agent` for `linux`,
- each for `amd64` and `arm64`, in the spelling of `GOOS` and `GOARCH`.

The names carry no version. `artifacts.allow` in the root lists them with their maximum size, and `make verify` fails when `make dist` writes anything else.

## Alternatives

- A version in each name: a link to the latest release needs a lookup first. The version is in the download path and in the binary (`go version -m`).
- Archives such as `.tar.gz`: one more step to install a single file, and a time and an owner inside that must be fixed for a reproducible build.
- `x86_64` and `aarch64`: a second spelling next to the one Go and container images use.

## Consequences

- Until the first release the names can change in one commit.
- After it, a new name is added beside the old one, and an old name goes only with a new record.
- A raw binary loses its executable bit on download, so the instructions need `chmod +x`.
- A new platform is one line in `artifacts.allow` and one entry in the `dist` target.
