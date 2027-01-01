# Contributing

## Before you start

Open an issue and wait until a maintainer accepts it. A pull request links its accepted issue.

You need Go 1.21 or newer, Git, Make and a C compiler (the race detector uses cgo). Go downloads the pinned toolchain from `go.mod`. `make verify` needs no Docker and no cluster.

## Make the change

1. Read [AGENTS.md](AGENTS.md) and the AGENTS.md of each directory you change.
2. Work with `make test-focus PKG=./path`. A new dependency needs a line in `deps.allow` and a licence in `licences.allow`.
3. Commit on a new branch. Any branch name works.
4. Run `make verify` after the commit, because it checks only the messages of commits that exist. If it fails, amend the commit and run it again. Pull requests run it and `make e2e`.

Every source file starts with these lines, in the comment style of its language:

```go
// SPDX-FileCopyrightText: Boyan Balev and contributors
// SPDX-License-Identifier: Elastic-2.0
```

## Commits

The subject is `type(context): summary`.

- Types: `build`, `chore`, `ci`, `docs`, `feat`, `fix`, `perf`, `refactor`, `revert`, `test`.
- Contexts: each directory under `internal/` except `kernel`, and `platform` for everything else.
- A breaking change has `!` before the colon.

Sign every commit off with `git commit -s`. The sign-off must carry the author's email and certifies the [Developer Certificate of Origin](https://developercertificate.org/) (DCO).

Do not add a `Co-Authored-By` line for an AI tool. The pull request names the tool, see [AI assistance](#ai-assistance).

## Licence of contributions

You keep the copyright of your work. With the sign-off you also agree to these terms:

- Your contribution is licensed under the [Elastic License 2.0](LICENSE). Where the DCO says "open source license", it means this licence.
- You grant the licensor, Boyan Balev, a perpetual, worldwide, non-exclusive, royalty-free, irrevocable licence to use, change, distribute, sublicense and sell your contribution under any terms, including commercial ones. The grant covers your copyright and any patent claim that your contribution needs. It passes to whoever takes over the project from the licensor.

## AI assistance

AI-assisted changes are welcome under three conditions:

- The pull request says which tool was used and for what.
- It links an accepted issue, like any other.
- The author can explain every line. Review stops when they cannot.

The person who signs off is the author and is responsible for the change.
