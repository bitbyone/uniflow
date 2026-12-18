# Guidelines

Conventions, not laws. The few hard rules are in
[architecture.md](architecture.md).

## Go

- Standard library first. Before adding a dependency, say why in the
  pull request.
- Name packages for what they provide. No `utils`, `models` or `helpers`.
- Adapters translate. When one starts deciding something, that logic
  belongs in a slice.
- Keep ports small, and declare them next to the code that uses them.
- Wrap errors with context, and handle each one once: log it or return it.
- Log with `log/slog`, using the keys `task`, `run`, `worker`, `project`
  and `err`.
- No global state, and no `init()` with side effects.

## Changing the architecture

Write an ADR (`docs/adr/`, from the template) and update
`architecture.md` in the same pull request. An accepted ADR is never
rewritten. A newer one supersedes it instead.

## Web UI

- Svelte 5 with runes, Vite and TypeScript, as an SPA with a small hash router.
- Only `web/src/lib/api.ts` talks HTTP.
- Live data comes from SSE: when an event arrives, refetch what it names.

## Tests and checks

- `make check` runs `golangci-lint`, `go test ./...` (archtest
  included) and the web build. CI runs the same.
- Tests that need PostgreSQL skip without `UNIFLOW_TEST_DATABASE_URL`.
  `make test-e2e` provides one.
- Test a module through its public API.

## Git

Keep pull requests small, with one concern each. Commit messages are in
the imperative mood.
