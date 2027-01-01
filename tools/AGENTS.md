# tools

Pinned versions of the development tools, as `tool` lines in `go.mod`. This module is not in `go.work`, so tool dependencies never reach the product.

Add a tool with `cd tools && GOWORK=off go get -tool <package>@<version>`, then run `GOWORK=off go mod tidy`. `make tools` builds them into `bin/`; `make verify` builds only the ones it needs.

zizmor is not a Go program. `zizmor.sha256` holds its version and the checksum of each archive. To update it, take the checksums from the release on GitHub and replace all four lines.
