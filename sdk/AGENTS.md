# sdk

Public Go module `github.com/balevdev/anakin/sdk`: the kit for writing capability adapters. Users import it, so a breaking change needs an ADR.

- From this repository it imports only `api`.
- It must build alone: `make verify` builds it with `GOWORK=off`.
- The first code arrives with T21.
