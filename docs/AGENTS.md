# docs

- `adr/`: decisions, in the format of [adr/README.md](adr/README.md).
- `context-map.md`: what each bounded context owns.
- `invariants.md`: every invariant and the one place that enforces it.
- `lessons.md`: defects that review caught, one line each.
- `roadmap/issues.json`: the export of the top-level Linear issues.

Linear is the source of the roadmap. Refresh the export when a task changes status, title or milestone: update `issues.json` and its `exportedAt`, run `make roadmap`, commit the three files together. `make verify` proves that ROADMAP.md and PROGRESS.md match the export, not that the export matches Linear.

Write short sentences and facts. Link to the code instead of repeating it.
