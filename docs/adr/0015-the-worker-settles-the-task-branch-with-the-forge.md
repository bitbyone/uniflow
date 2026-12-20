# 0015. The worker settles the task's branch with the forge

- Status: accepted
- Date: 2026-12-19

## Context

Every run of a task works on its branch, `uniflow/task-<id>`. The control
plane told unibox to make it for a task's first run and to take it for
any later one, on the guess that a run which started had made it. unibox
makes a new branch in the task's clone but puts it on the forge only when
the agent pushes. A run that pushed nothing, such as one that only asked
a question, left no branch, and every later run of the task failed: unibox
found no branch to take.

The control plane cannot ask the forge; the worker's machine can, with
the credentials unibox uses.

## Decision

- The control plane sends each repository's base branch with the task
  branch (`protocol.Branch.Base`), beside its guess (`Create`, `From`).
- Before a run, the worker asks the forge (`git ls-remote`) whether the
  task branch is there, and has unibox take it when it is and make it
  from the base when it is not.
- Where the forge cannot be asked, the control plane's guess stands.

## Consequences

- A task can go on after any run, whatever it pushed.
- A run waits up to 30 seconds per repository for the forge before it
  starts.
- A worker that does not know `Base` ignores it and keeps the old
  behaviour.
