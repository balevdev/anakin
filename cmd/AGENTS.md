# cmd

One directory per binary:

- `anakind`: the control plane.
- `anakin`: the command-line client.
- `anakin-agent`: runs in a managed cluster.

A `main` package reads configuration, connects contexts to their adapters and starts them. Logic belongs in `internal/`. Until a command works it prints "not implemented" and exits 1.
