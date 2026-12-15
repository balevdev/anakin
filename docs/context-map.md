# Context map

Decided in [ADR 0002](adr/0002-bounded-contexts.md). Import rules are in [internal/AGENTS.md](../internal/AGENTS.md).

| Context | Owns | Main tasks |
| --- | --- | --- |
| `identity` | Users, projects, roles, tokens, tenancy | T05, T23 |
| `engine` | Plan, diff, apply, explain, eject | T06 |
| `fleet` | Clusters, providers, transport, agent tunnel, capability adapters | T07, T19, T20, T21, T25, T26 |
| `apps` | App, Environment, Release, Rollout, configuration | T08, T11, T22 |
| `delivery` | Sources, builds, registry | T09 |
| `edge` | Domains, routing, TLS | T10 |
| `insight` | Read model, audit trail, logs, metrics, metering | T13, T16, T27 |

Two parts are not contexts:

- `kernel`: code every context shares. It knows no context.
- `surface`: the API handlers, and the clients built on them. It may use every context; none may use it.

`platform` is a commit scope and a Linear label for work no single context owns.

## How contexts talk

1. Through Kubernetes objects: one context writes an object, another watches it.
2. Through a small interface in the consumer's `port` package, connected in `cmd/`.

If three contexts declare the same port interface, the boundary is probably wrong. Move it with an ADR.
