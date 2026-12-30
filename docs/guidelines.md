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
- Log with `log/slog`, using the keys `thread`, `run`, `worker`, `project`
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
- **Components:** pages compose shared components and hold the page's
  own logic. Look in `#lib/ui` first: `Page` (title, crumbs, actions),
  `Tabs`, `Card`, `Side`, `Stats` and `Stat`, `State`, `Avatar`, `Meter`,
  `ThreadTable`, `Actions`, `Dialog`, `FormActions`, `IconButton`, `Empty`,
  `ErrorNote`, `Logo`, `Doing`, `AtWork`, `Answers`. Then Web Awesome (`<wa-button>`, `<wa-input>`,
  `<wa-select>`…), imported in `#lib/webawesome.ts`. Write a component
  only for what neither has, and put it in `#lib/ui` once a second page
  needs it.
- **Actions of a page:** one main action is a button, all others are in the
  menu beside it (`Actions`, the first is the main one); never two buttons
  side by side. Where tabs are pages with subtitles and actions of their
  own, the page is `tabbed`: those are under the tabs, so that the tabs do
  not move.
- **Waiting:** whatever goes on or is waited for is one line, `Doing`: what
  it is, for how long, and that it stands, takes longer than usual or
  failed. Never a spinner alone, and never a state that is not known to be
  true.
- **Forms:** read Web Awesome's values with `#lib/dom.ts` (`value(e)`,
  `checked(e)`) in `oninput` / `onchange` handlers. A form over the page is
  a `Dialog`; it closes by `open`, and `onclose` runs once it is gone.
  One for something new is `fresh` and starts in its first field; one
  for what there is does not, as the person may only look. Ask with
  `confirmed` (`#lib/ui/confirm.svelte.ts`) before what is not undone,
  never with the browser's own dialogs.
- **Look:** `web/src/styles/tokens.css` is the one place that says a
  colour, a shadow, a radius or a size, for light and dark
  ([ADR 0026](adr/0026-the-web-ui-has-a-design-system.md)). Use a token by
  what it means (`--uf-card`, `--uf-line`, `--uf-failed-text`), or Web
  Awesome's (`--wa-space-*`, `--wa-font-size-*`); never a colour in a page.
  Gaps, paddings and margins are steps of its scale, never pixels, which
  `internal/archtest` checks.
  `styles/base.css` dresses the elements and Web Awesome's parts and has
  the few layout classes (`.stack`, `.row`, `.cards`, `.fields`, `.list`,
  `.beside`). A component's `<style>` is for its own layout only.
  What a page, a card or a form does stands at its right end, the main
  button last: on a phone that is where the thumb is.
- **Where a finger writes** (`onTouch`: a phone, a tablet) a field opens
  larger over the keyboard, by itself: `Composer`, and `Full` for the
  editor of a long text. The menu (`#lib/ui/menu.svelte.ts`) is kept whole,
  as icons or hidden, and is over the page while one picks in it.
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
- `make test-browser` runs `web/test` in Chromium and, as a phone, in
  WebKit, with Playwright, against the built SPA and a server on
  `memstore`. A test there does what a person does and reads what they
  see; what is the domain's is tested in Go. Each makes a persona of its
  own (`web/test/helpers.ts`), as they share a server.
- `make check` runs `golangci-lint`, `go test ./...` (archtest included)
  and the web build, as CI does.

## Git

Keep pull requests small, with one concern each. Commit messages are in
the imperative mood.
