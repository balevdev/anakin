# Anakin

A control plane for running applications on Kubernetes clusters. It is at the start of its roadmap: the commands under `cmd/` print "not implemented".

- Plan: [ROADMAP.md](ROADMAP.md). State: [PROGRESS.md](PROGRESS.md).
- Structure: [docs/context-map.md](docs/context-map.md). Decisions: [docs/adr](docs/adr/README.md).
- Contributing: [CONTRIBUTING.md](CONTRIBUTING.md). Coding agents start at [AGENTS.md](AGENTS.md).
- Vulnerabilities: [SECURITY.md](SECURITY.md).

## Check the repository

Needs Go, Git, Make and a C compiler. Go downloads the pinned toolchain itself.

```sh
make verify
```

## Licence

[Elastic License 2.0](LICENSE). The source is available, and you may use, change and self-host Anakin, also inside a company. You may not offer it to third parties as a hosted or managed service. For other terms, ask the licensor, Boyan Balev.

The name is covered by [TRADEMARK.md](TRADEMARK.md).
