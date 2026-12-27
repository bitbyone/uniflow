# 0032. Instructions have placeholders, filled in at a run

- Status: accepted
- Date: 2026-12-27

## Context

Instructions say names: who the agent is, who leads, which project. They
are written once and given to many, and names change: a persona renamed
from Chief to Boss was still told *You are the Chief*. Before
[ADR 0028](0028-what-agents-get-is-composed-of-blocks.md) a persona's text
was a Go template, which no one could write without knowing one.

## Decision

- Instructions (a block's text) may hold **placeholders**:
  `{{personas.chief.name}}`. `me` is the agent the text is for, `project`
  the project or room it works in, and `personas.<id>`, `projects.<id>`
  (rooms too) and `mcp.<id>` are any of those there are. An id does not
  change, so a renamed thing needs no change to the texts; where it is a
  number, people are shown the name in its place.
- They are values only: no conditions, no loops, no functions.
- They **stay plain text** where they are kept, as mentions do
  ([ADR 0030](0030-texts-mention-documents-and-uniflow-checks-them.md)).
  `core/blocks` puts the values in when a prompt is composed, for a run
  and for the preview alike. Values are put in last and once, so that an
  `@` or braces in one mean nothing.
- One of these roots that stands for nothing is refused when the text is
  saved. Any other double braces are the person's own, and `${{ … }}` too:
  they stay as written. A thing that went since is said to be not
  available, as a mention is.
- A level alone does not know them all: a persona's text seen outside a
  project keeps `{{project.name}}` as it is.
- The editor draws a placeholder as a **badge**, dragged in from beside the
  text, put in by a click, or written after `{{`. It shows the key or, for
  whom one is looking at, the value: all switched at once, or one. All that can be named is
  there, by its kind: a thing dragged in puts its name, and opened, it
  offers what else there is to say of it. Skills and documents are there
  too, as mentions. It is
  CodeMirror, whose document is the text itself, so that undo, pasting,
  phones' keyboards and the caret are not ours to build. Documents and
  mentions are edited in it too.

## Consequences

- The web UI has four packages more, and what they bring.
- Documents have no placeholders: they are files, the same for everyone.
- The texts uniflow itself brings keep their Go templates (ADR 0027).
- A new value is a line in `places`; the web UI learns of it from the
  server.
