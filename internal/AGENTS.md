# internal

`kernel` holds code every context shares. `surface` holds the API handlers. Every other directory is a bounded context; [docs/context-map.md](../docs/context-map.md) says what each one owns.

| Package | Holds | Must not |
| --- | --- | --- |
| `<context>/domain` | Pure types and rules | Do I/O or use a Kubernetes client |
| `<context>/app` | Use cases | Know a concrete external system |
| `<context>/port` | Interfaces this context needs from others | Hold implementations |
| `<context>/adapters` | Kubernetes, databases, HTTP | Hold business rules |

Imports, checked by depguard in `.golangci.yml`:

- A context imports `api/`, `internal/kernel` and its own packages, nothing else from this repository.
- `kernel` imports the standard library, `api/` and itself.
- `domain` has an allow list: `api/`, `internal/kernel`, its own `domain` packages and pure libraries. Add a package to it only if the package is pure.
- `surface` may import every context. No context and not the kernel may import `surface`.

To use something from another context, read its Kubernetes object, or declare a small interface in your own `port` package and connect it in `cmd/`.

A new context needs its directory, a rule and an entry in the `domain` rule in `.golangci.yml`, a row in the context map and an ADR. `make verify` fails without the two rule changes; review checks the row and the ADR.
