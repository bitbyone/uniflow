# 0026. The web UI has a design system of its own on Web Awesome

- Status: accepted
- Date: 2026-12-24

## Context

The web UI used Web Awesome's default theme as it comes (ADR 0007), and
each page put its own paddings, panels and headings on top. Pages that do
the same thing looked different, the menu across the top ran out of room,
and a change of look meant a change of every page.

## Decision

- **Web Awesome stays** the source of controls and of the palette. uniflow
  has a theme on top of it, not another library.
- **Semantic tokens** (`--uf-*`) in `web/src/styles/tokens.css` say every
  colour, shadow, radius and size by what it is for: a card, a line, a
  failed state. Light and dark differ only there. Web Awesome's own tokens
  are set to match in the same file.
- **`styles/base.css`** dresses the elements and Web Awesome's parts, so a
  plain `<wa-button>` or `<table>` looks right with nothing added.
- **Shared components** in `web/src/lib/ui` are what pages are made of. A
  page has no colours of its own.
- **The menu is a sidebar**: the project one is in, then what all projects
  share. Tabs across the page are for the parts of one thing. On a phone
  the sidebar is a drawer and a bar at the bottom has the main places.
- **Fonts are bundled** (Inter, JetBrains Mono); nothing is loaded from a
  CDN.

## Consequences

- A change of look is a change of tokens or of one component.
- The theme styles Web Awesome through its tokens and `::part()`, so an
  update of Web Awesome needs a look at the pages.
- What a page needs and the shared components do not have goes to them
  first, which takes longer than a style in the page.
