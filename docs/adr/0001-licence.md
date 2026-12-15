# 0001: Elastic License 2.0

Status: accepted
Date: 2026-12-15
Door: one-way

## Context

The repository is public, so the licence is a commitment from the first push. Anyone should be able to self-host Anakin. Nobody should be able to resell it as a service, and commercial licences stay with the owner.

## Decision

The whole repository, including the `api` and `sdk` modules, is licensed under the Elastic License 2.0. The licensor is Boyan Balev.

Contributors keep their copyright, sign off each commit under the Developer Certificate of Origin, and let the licensor use and sell their work under other terms. [CONTRIBUTING.md](../../CONTRIBUTING.md) holds that grant. The name is handled separately in [TRADEMARK.md](../../TRADEMARK.md).

## Alternatives

- A permissive licence such as MIT: anyone may sell a hosted Anakin.
- AGPL-3.0: allows resale as long as the source is published, and many companies do not accept it.
- Business Source License or Functional Source License: each version becomes permissive after a few years.
- A separate contributor licence agreement: the same grant, with a signing step before each first contribution.

## Consequences

- The project is source-available. No text calls it open source.
- The licence forbids a hosted or managed service for third parties. It does not expressly forbid charging to install Anakin on a customer's own servers.
- An adapter that imports `api` or `sdk` carries the terms of this licence for that part.
- A version that is already published keeps its licence. A later change applies only to new versions.
- `make verify` checks the headers and the sign-off of each commit.
