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

- `go test ./...` finishes in seconds and needs nothing running. The
  end-to-end test in `internal/e2e` runs server, worker, MCP and the demo
  agent in one process on `memstore`.
- A test describes behaviour: its name says what the system does
  (`TestAnswerResumesWaitingAgent`), and its body reads as setup → action →
  expectation. Test through public APIs, not internals.
- Fake what is external (store, gateway, Slack, Kroki) with small
  hand-written fakes. No mocking frameworks, and no sleeps where a channel
  or a poll with a deadline will do.
- Integration tests carry `//go:build integration` and start what they
  need with testcontainers. `make test-integration` runs them.
- `make check` runs `golangci-lint`, `go test ./...` (archtest included)
  and the web build, as CI does.

## Git

Keep pull requests small, with one concern each. Commit messages are in
the imperative mood.
