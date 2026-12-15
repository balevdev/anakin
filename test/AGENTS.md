# test

`e2e/` holds the journeys that need a real cluster. Each test file starts with `//go:build e2e` and runs with `make e2e`.

There are no journeys yet, so `make e2e` passes without testing anything. It fails if a file there does not compile. T06 and T12 add the first ones.

Unit tests live next to the code they test.
