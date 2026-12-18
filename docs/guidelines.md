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

The stack is described in [ADR 0007](adr/0007-web-ui-stack.md).

- **Pages** are SvelteKit routes in `web/src/routes`, with no server
  rendering. A page's `+page.ts` prefetches its queries, and its
  `+page.svelte` reads them with `createQuery`.
- **Data:** only `#lib/api.ts` talks HTTP. Every query key and query
  option is in `#lib/queries.ts`. Writes use `createMutation`, and the
  live events in `#lib/live.ts` invalidate what changed. Nothing is cached
  outside TanStack Query.
- **Components:** use Web Awesome first (`<wa-button>`, `<wa-input>`,
  `<wa-select>`, `<wa-dialog>`, `<wa-badge>`, `<wa-card>`…), imported in
  `#lib/webawesome.ts`. Read their values with `#lib/dom.ts`
  (`value(e)`, `checked(e)`) in `oninput` / `onchange` handlers, and
  close a dialog with `onClosed(…)`: its selects send the same
  `wa-after-hide` up. Write a
  Svelte component only for an app-specific composition that repeats.
- **Look:** Web Awesome's default theme in light and dark. Use its
  tokens (`--wa-color-*`, `--wa-space-*`, `--wa-font-size-*`) and never a
  colour of our own. Keep it dense: `size="s"` on controls in toolbars and
  tables, panels (`.panel`) on the lowered page background, and edit forms
  in a `<wa-dialog>`.
- **Icons:** `<wa-icon name="…">` with a name registered in
  `#lib/icons.ts`. Add new ones there; nothing is loaded from a CDN.
- **Copy:** short labels in sentence case, and quiet hints under fields
  rather than paragraphs.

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
