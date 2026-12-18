# 0009. Runs live in Rex sessions

- Status: superseded by 0012
- Date: 2026-12-18

## Context

`unibox run` runs an interactive agent, so a run needs a terminal that
outlives the worker's connection, that the worker can type into and read,
and that the person can open. ADR 0004 used tmux for it. The person uses
[Rex](https://www.superlogical.com/rex/), which unibox already opens tasks
in, and does not want tmux.

## Decision

- Each run is a Rex session `uniflow-<run>` on the worker's machine:
  `rex new … -- unibox run --spec <file>`. Rex's server keeps it whether
  or not a client looks.
- The worker types the message notification with `rex send --submit`,
  learns that the run ended with `rex wait`, and ends it by destroying the
  session. Its log is read with `rex capture` every few seconds: the lines
  new on the screen.
- The person opens a run in Rex: on the machine, or from a Rex that has it
  as a remote host. The run's attach command says `rex focus -s
  uniflow-<run>`.
- The rest of ADR 0004 stands: a fresh unibox task per run, messages
  pushed as a notification and read with `read_messages`.

## Consequences

- A worker machine needs a Rex server (`rex server start`, or Rex for
  Mac). tmux and the worker's SSH host setting are gone.
- The log is what the screen showed, not a byte stream; Rex's data stream
  could replace polling later.
- Destroying a session (`rex api call -s <id> session.destroy`) is not yet
  tried against a real Rex server.
