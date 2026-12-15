# api

Public Go module `github.com/balevdev/anakin/api`: protobuf definitions and CRD Go types. Users import it, so a breaking change needs an ADR.

- It imports nothing else from this repository.
- It must build alone: `make verify` builds it with `GOWORK=off`.
- The first types arrive with T03.
