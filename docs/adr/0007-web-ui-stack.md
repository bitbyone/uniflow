# 0007. Web UI: SvelteKit routing, TanStack Query, Web Awesome

- Status: accepted (supersedes the web UI part of 0001)
- Date: 2026-12-18

## Context

The first web UI was plain Svelte with a hand-written hash router,
hand-written CSS and ad-hoc fetching. The UI is for monitoring,
debugging and configuration, and it will grow (more pages, and later
workflow graphs). It needs ready-made components, a consistent look, and
data loading that can be inspected.

## Decision

- **SvelteKit, for routing and `load` only.** It is an SPA built with
  `adapter-static` (`ssr = false`, `index.html` as the fallback) into
  `web/dist` and embedded in `uniflow`. There are no server routes, form
  actions or remote functions: the Go control plane is the only backend.
- **Data through TanStack Query.** Query keys and options live in
  `web/src/lib/queries.ts`. A page's `load` prefetches them
  (`ensureQueryData`), and its component reads them with `createQuery`
  under the same key. Changes go through `createMutation`. Live events
  (SSE) invalidate the keys they name (`web/src/lib/live.ts`). The
  devtools are in every build, off until turned on in the header, and are
  loaded only then.
- **Web Awesome (free) components**, used directly as `<wa-*>` elements.
  We do not wrap them one-to-one. Only app-specific compositions become
  Svelte components. Each component in use is imported in
  `web/src/lib/webawesome.ts`. Other OSS Svelte components may be added
  where Web Awesome has nothing that fits, with the reason in the PR.
- **Look:** Web Awesome's default theme, light and dark (the system's by
  default, switchable in the header), dense. Styles use Web Awesome's
  tokens (`--wa-*`) only.
- **Icons** are bundled from Font Awesome Free (`web/src/lib/icons.ts`),
  so that the UI works without a CDN.

## Consequences

- SvelteKit 3 resolves `#lib/...` (package.json `imports`), with file
  extensions, in place of `$lib`.
- The SPA is about 1 MB with the devtools chunk, which loads only on demand.
- Svelte's a11y checks cannot know that `wa-*` elements are interactive.
  Those warnings are filtered for `wa-*` in `vite.config.ts`.
