# Anakin: index for contributors and coding agents

Read this file, then the AGENTS.md of the directory you change.

## Commands

| Command | Use |
| --- | --- |
| `make test-focus PKG=./internal/apps/app RUN=TestName` | One package while you work |
| `make fmt` | Format all Go code |
| `make verify` | Every check that needs no cluster. Commit first: it checks the messages of committed work only |
| `make e2e` | The journeys that need a cluster |
| `make dist` | The ten release binaries and their checksums |
| `make images`, `make run-images`, `make vuln`, `make renovate-config` | What `nightly` runs; they need the network |
| `make roadmap` | Render ROADMAP.md and PROGRESS.md after a new export |

`make verify` and `make e2e` are the only gates. Add a check to one of them; do not add a third.

## Where things are

| Path | Content |
| --- | --- |
| [api/](api/AGENTS.md) | Public API types, own Go module |
| [sdk/](sdk/AGENTS.md) | Public adapter kit, own Go module |
| [cmd/](cmd/AGENTS.md) | The binaries `anakind`, `anakin`, `anakin-agent` |
| [internal/](internal/AGENTS.md) | The kernel, the bounded contexts and the API surface |
| [web/](web/AGENTS.md), [desktop/](desktop/AGENTS.md) | Web console and desktop app |
| [deploy/](deploy/AGENTS.md) | Installation manifests |
| [docs/](docs/AGENTS.md) | Decisions, context map, invariants, lessons, roadmap export |
| [test/](test/AGENTS.md) | End-to-end journeys |
| [hack/](hack/AGENTS.md) | Checks of the repository itself |
| [tools/](tools/AGENTS.md) | Pinned tool versions, own Go module |

## Rules

1. A context imports only `api/`, `internal/kernel` and its own packages. See [docs/context-map.md](docs/context-map.md).
2. `domain` packages do no I/O and use no Kubernetes client.
3. Each invariant is enforced in one place and listed in [docs/invariants.md](docs/invariants.md).
4. A linter finding is fixed in the code. `nolint` needs the linter's name and a reason, and never covers depguard.
5. A decision that is hard to reverse gets an ADR in [docs/adr/](docs/adr/README.md).
6. Commits are `type(context): summary` with a sign-off (`git commit -s`). See [CONTRIBUTING.md](CONTRIBUTING.md).
7. Read [docs/lessons.md](docs/lessons.md). When a mistake happens twice, the same pull request adds a lint rule, a script or an AGENTS.md line against it.

This file stays under 100 lines. Detail belongs in the AGENTS.md of a directory.
