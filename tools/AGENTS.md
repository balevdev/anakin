# tools

Pinned versions of the development tools, as `tool` lines in `go.mod`. This module is not in `go.work`, so tool dependencies never reach the product.

Add a tool with `cd tools && GOWORK=off go get -tool <package>@<version>`, then run `GOWORK=off go mod tidy`. `make tools` builds them into `bin/`.
