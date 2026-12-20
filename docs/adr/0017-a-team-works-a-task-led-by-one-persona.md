# 0017. A project's team works a task, led by one of its personas

- Status: accepted
- Date: 2026-12-20
- Accepts in part: 0010, 0011

## Context

A project had one persona, which every task of it ran. The person wants a
team per project, one persona of it the lead, who hands work to the
others and talks with them in the task's thread ([ADR 0010](0010-agents-collaborate-in-a-thread.md)).
0010 also has an orchestrator that watches the channel and starts
threads, and 0011 per-project instances of personas; neither is needed
for a team to work a task, and both are left for later.

## Decision

- **A project has a lead and a team.** `Project.Persona` is the lead;
  `Project.Team` the other personas that may take part in its tasks.
- **A task has a lead**: the persona its first message names
  (`architect: …` or `@architect …`, the persona's name, of the project's
  lead or team), the one chosen in the web UI, or else the project's
  lead.
- **Each persona works a task in runs of its own**, at most one active at
  a time, each with its job token, on a branch of its own:
  `uniflow/task-<id>` for the lead, `uniflow/task-<id>-<persona>` for the
  others, made from the lead's branch when the forge has it, else from
  the base. The lead brings the work together.
- **A message has a recipient** (`Message.To`): a persona, or no one for
  the thread. The person's message that names a persona of the task's
  team goes to that persona; any other goes to the lead. An agent reads
  what is for it (`read_messages`): the lead the person's messages to the
  thread, each persona what is addressed to it.
- **Agents work together through two tools** beside `ask_human`:
  - `delegate(to, brief)`, the lead's alone: brings a persona of the team
    in, or gives one at work more to do. A persona with no active run
    gets one.
  - `send_message(to, text)`: to another persona working on the task, or
    `lead`.
- **`finish` of a persona other than the lead ends its run** and hands
  its summary to the lead. The lead's ends the task, and is refused while
  another persona is at work. A persona's run that fails tells the lead;
  the lead's fails the task and stops the others.
- **A message has a kind** (`Message.Kind`): a handoff (`delegate`), a
  result (another persona's `finish`), or a note between agents
  (`send_message`). Slack shows handoffs and results under the persona's
  name; notes are in the web UI only.
- The task waits for the person while any persona's question is open.

## Consequences

- One task can hold several worker slots at once; a persona brought in
  waits in the queue like any run.
- A persona's prompt says who is on the team and how to reach them,
  whatever its template, so templates need no change.
- The person reaches any persona of the team by naming it; Slack shows
  one app, and each persona's posts under its name and icon.
- Still open from 0010: an orchestrator that watches the channel, and
  rules for how many agents a thread or project runs at once. From 0011:
  per-project instances and a knowledge base.
