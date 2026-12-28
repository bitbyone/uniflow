# 0034. Agents post pictures from their sandbox

- Status: accepted
- Date: 2026-12-28

## Context

An agent could show the person a diagram, which the control plane renders,
and no other picture: a screenshot of the page it changed, a chart, a
mock-up. It could only name the file, which is in a sandbox the person
does not look into. A tool call carries text, and a model cannot write a
picture into one.

## Decision

- **`post_image` takes a path, and the worker reads the file** from the
  sandbox of the run's env, through sbx, as the agent's user. It sends it
  on within the tool call, whose arguments become the path, the caption and
  the data. The control plane still never reaches a sandbox.
- A picture is a PNG, JPEG, GIF or WebP by its content, not its name, and
  at most 10 MB. Messages between a worker and the control plane may be
  16 MB for it, as base64 makes a picture larger.
- It is an attachment of a message in the task's thread, as a diagram is,
  so the web UI and Slack show it. The run's log and the task's steps keep
  the path, the caption and the size, not the picture again.
- In Slack a file cannot be posted under a persona's name. One with an app
  of its own posts it itself; for any other, uniflow's app says whose it is.
- A diagram is put on white with a margin, as Mermaid draws dark lines on a
  transparent ground, which a dark theme swallows.

## Consequences

- The person sees what an agent made without opening its sandbox.
- An agent can post any picture its user can read in the sandbox, those of
  other tasks there too. They share the sandbox already.
- An SVG or a PDF is not shown; the agent has to render it first.
- A worker older than this has no such tool, and a control plane older than
  this refuses it.
