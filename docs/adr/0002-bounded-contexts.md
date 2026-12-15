# 0002: Seven bounded contexts in one Go module

Status: accepted
Date: 2026-12-15
Door: two-way until M1, expensive after it

## Context

Thirty tasks, many written by coding agents, land in this repository. Without a checked structure each one adds its own.

## Decision

The control plane is one binary with seven contexts: identity, engine, fleet, apps, delivery, edge and insight. Each has `domain`, `app`, `port` and `adapters` packages under `internal/<context>/`. [The context map](../context-map.md) lists what each owns.

A context imports only `api/`, `internal/kernel` and its own packages. `domain` is pure. `internal/surface` is the API edge and may import contexts. depguard enforces this in `make verify`, and a fixture proves that it does.

`api` and `sdk` are separate Go modules because users import them. `tools` is separate so that tool dependencies stay out of the product.

## Alternatives

- One Go module per context: stronger isolation, but versioning between modules that always ship together.
- go-arch-lint: a nicer component model, but a second linter and a second configuration next to depguard.
- A custom analyzer: would see transitive imports, but it is code to maintain before there is a product.

## Consequences

- depguard sees direct imports only. The kernel is therefore limited to the standard library and `api/`.
- A new context needs a rule, and a test fails without one.
- If the same port interface appears in three contexts, the boundary moves with a new ADR before M1.
