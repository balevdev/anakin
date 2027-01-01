# tools

Pinned versions of the development tools, as `tool` lines in `go.mod`. This module is not in `go.work`, so tool dependencies never reach the product.

Add a tool with `cd tools && GOWORK=off go get -tool <package>@<version>`, then run `GOWORK=off go mod tidy`. `make tools` builds them into `bin/`; `make verify` builds only the ones it needs. `go install` leaves an unchanged binary alone, so the Makefile touches it to mark it as built.

`go.yaml.in/yaml/v4` is replaced by v4.0.0-rc.3: actionlint v1.7.12 does not compile with the v4.0.0 that ko asks for. Renovate leaves it alone. Remove the `replace` line and the rule in `renovate.json` when a newer actionlint compiles without them.

zizmor is not a Go program. `zizmor.sha256` holds its version and the checksum of each archive. To update it, take the checksums from the release on GitHub and replace all four lines.
