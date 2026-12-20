# 0019. Projects run flows of steps, and personas remember

- Status: accepted for flows; memory proposed
- Date: 2026-12-20

## Context

A task's lead decides today whom to bring in and when (ADR 0017). The
person wants to set the way work goes on a project in the web UI: which
persona does what, in which order, how often a review loops back and
when it stops, with what model and budget, and who may read and update
which memory. ADR 0018 keeps each step of a task; this proposes what
runs those steps and what they remember.

## Decision

### Flows

- A project has **flows**, edited in its space as a graph, versioned,
  one of them its default. "Free" (the lead decides, as now) stays a
  flow of one step.
- A flow is **steps** joined by **transitions**, written as YAML
  (`projects.FlowDef`):
  - an *agent step*: a persona, what it is to do (`do`, a template of
    the outputs of earlier steps and the round), and what it may end
    with (`outcomes`, such as `approved` / `changes`);
  - a *free step* (`free: true`): its persona leads as a task's lead
    does without a flow, and hands work to the team;
  - a *human step* (`ask`, `options`): a question to the person, whose
    answer is the outcome.
  - `on` says where each outcome goes, `next` where the step goes
    otherwise, `done` if neither; `done` and `fail` end the task.
  - A step runs at most `max_visits` times in a task, which bounds a
    loop; `on_max` says where it goes then: another step, `fail`, or
    `ask`, which asks the person for one more round, to finish, or to
    fail.
- Each step can set **parameters**: model and effort over the persona's,
  how many turns, how long, and a budget in tokens or cost.
- A task runs its project's default flow, the one its first message
  names (`flow:review …`) or the web UI picks; a first message that
  names a persona (`architect: …`) runs none, led by that persona, as
  does a project with no default. The task keeps the flow's text as it
  started (`task_flows`), so that editing a flow changes no task at
  work. The control plane runs it as a state machine: each step is a
  run of its persona on the task's branch, `finish` takes the step's
  outcome, and the step's persona is the task's lead while it runs. A
  task reopened runs its flow again from the start, with what its steps
  handed on before. Every step entered and the flow's end are events of
  the task (ADR 0018).
- **The text is the flow.** The project's space edits it as text beside
  its graph; the graph's forms (a step's kind, persona, model, effort,
  what to do, outcomes and where they go, its loop) change the text,
  keeping what else it says. The control plane checks it against the
  project's team as it is written, and refuses to save a flow with
  errors.

### Memory (proposed, not decided)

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

## Consequences

- The lead's way stays, as a project's default or a free step of a flow.
- A step's budget (turns, time, tokens) and parallel steps are not there
  yet; the step's model and effort are.

## Open

- Memory: which scopes are written without the person.
