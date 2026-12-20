# 0018. A task keeps the steps it went through

- Status: accepted
- Date: 2026-12-20

## Context

With a team on a task (ADR 0017) the person needs to see how its personas
worked together: who wrote to whom and when, what each handed over, what
each run was told and used. The thread shows messages; runs, logs and
tool calls are kept apart, as text. Deterministic flows of steps, which
the person will set up per project, need the same record: a step is a
thing that happened, with its actor, its target and its data.

## Decision

- **A task keeps events** (`tasks.Event`, table `task_events`): when,
  what kind, who did it (actor and its kind), for whom (target), a
  one-line summary and the details as JSON. Kinds: the task's state, a
  message (with its kind and question), a run queued, given to a worker
  (with its prompt and branches), started and ended (with its usage), a
  tool call (its arguments, what came back or why it failed, how long it
  took), and a turn (what it used).
- Events are written by the slices as they act, in the transaction of
  the change, and published live (`task.event`).
- **No credential is kept**: tool arguments lose `job_token`, and the
  prompt has its job token replaced.
- The web UI shows a task's **collaboration**: a sequence of the steps in
  a lane for the person and each persona, arrows for what went from one
  to another and bars for runs; a graph of who wrote to whom; each
  step's details; and the steps as a table.
- `GET /api/tasks/{id}/events` serves them.

## Consequences

- Tasks started before this record nothing.
- The record grows with every tool call; long texts are cut at 16 KB.
- A flow engine (ADR 0019) writes its steps here too, and is shown by
  the same view.
