# 0019. Projects run flows of steps, and personas remember

- Status: proposed
- Date: 2026-12-20

## Context

A task's lead decides today whom to bring in and when (ADR 0017). The
person wants to set the way work goes on a project in the web UI: which
persona does what, in which order, how often a review loops back and
when it stops, with what model and budget, and who may read and update
which memory. ADR 0018 keeps each step of a task; this proposes what
runs those steps and what they remember.

## Proposal

### Flows

- A project has **flows**, edited in its space as a graph, versioned,
  one of them its default. "Free" (the lead decides, as now) stays a
  flow of one step.
- A flow is **steps** joined by **transitions**:
  - an *agent step*: a persona, an instruction template that can use the
    task and the outputs of earlier steps, and what it hands back (a
    summary, and optionally an outcome from a fixed set such as
    `approved` / `changes`);
  - a *human gate*: a question to the person with fixed answers;
  - a *parallel step*: the same instruction to several personas, joined
    when all hand back.
  - A transition goes on an outcome, or by default. A transition back is
    a **loop**: it has a maximum number of rounds and what happens when
    they run out (ask the person, or fail).
- Each step can set **parameters**: model and effort over the persona's,
  how many turns, how long, and a budget in tokens or cost.
- A task runs its project's default flow, or the one its first message
  names (`/flow review …`) or the web UI picks. The control plane runs
  the flow as a state machine kept in PostgreSQL; each step is a run of
  its persona, and `finish` takes the step's outcome.

### Memory

- **Scopes**: the project's knowledge, each persona's memory on the
  project, and the task's notes.
- **Access** per persona and scope (none, read, write), set in the
  project's team.
- **Tools**: `recall(scope, query)` and `remember(scope, text)`; and a
  step can be set to update a scope when it ends.
- **Policy** per scope: written at once, or proposed to the person, who
  takes or drops it in the web UI.
- Entries are kept in PostgreSQL with where they came from (task, run,
  event); every read and write is an event of the task.

## Open

- Whether a flow replaces the lead or can contain a free step.
- A graph editor, or a text definition shown as a graph.
- Which memory scopes are written without the person.
