# Invariants

Each invariant is enforced in one place. Readers rely on it and do not check it again.

| ID | Invariant | Enforced by | Proven by | Known gap |
| --- | --- | --- | --- | --- |
| I-PL-1 | No context imports another context's packages | depguard rules in `.golangci.yml` | `hack/repo/boundaries_test.go` | Direct imports only. The kernel is limited to the standard library and `api/` so that little can leak through it. Files behind a build tag that is not active, such as `//go:build windows` on Linux, are not linted |
| I-PL-2 | `make verify` and `make e2e` are the only gates; pull request checks call both and nothing else | `TestWorkflows` in `hack/repo/harness_test.go` | the same test | Required checks are set on GitHub, outside the repository |
