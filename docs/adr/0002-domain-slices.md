# 0002. Domain in slices, technical adapters shared

- Status: accepted
- Date: 2026-12-18

## Context

A single domain core grows into one big package, while fully separate
feature modules duplicate the infrastructure and make flows that cross
features (task → run → worker) awkward.

## Decision

- The domain lives in slices under `internal/server/core/` (`config`,
  `projects`, `fleet`, `tasks`, `runs`), and they form a DAG.
- Adapters (`store`, `hub`, `api`, `slack`, `bus`, `render`) are shared
  across slices. `store` implements every slice's store port.
- A transaction travels in the `context.Context`, so that use cases of
  several slices can commit together.
- A lower slice triggers a higher one only through a hook interface it
  declares.

## Consequences

- Each slice can be read and tested on its own.
- Adding a slice means updating `architecture.md` and `internal/archtest`.
