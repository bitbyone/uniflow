# 0029. Company agents work in rooms, outside the projects

- Status: accepted
- Date: 2026-12-26
- Supersedes in part: 0020 (the control project)

## Context

The person wants agents of the company itself, invited to channels such
as #all-hands or #product-exploration: they manage rather than build,
look after uniflow's settings, see how every project goes, and hand work
to them. They are on no project's team.

uniflow had a control project (ADR 0020), whose agents plan its
configuration. It was a project in name only: any persona could be in it,
it asked for repositories, and every message in its channel started a
task, which a channel where people talk among themselves cannot have.

## Decision

- **A persona is a company agent or not** (`Persona.company`), and stays
  what it was made as.
- **A room** (`Project.room`) is a Slack channel outside the projects,
  with a lead, others, and blocks of its own, so that the same agent may
  act otherwise in each. It is kept as a project is, as tasks, blocks and
  runs are the same there; it has no repositories and no flows, and the
  web UI shows it under Company. It replaces the control project.
- **Company agents are in rooms only, the others in projects only.** The
  database holds to it, by foreign keys over a persona's name and kind.
- **In a room uniflow speaks when spoken to**: a message that mentions the
  app or starts by naming one of the room's agents opens a task, and so
  does one inside a thread people began, which the agent then gets whole.
  Replies in a task's own thread go to it, as anywhere.
- **What company agents may do**, over tools other agents are refused:
  - see everything: `uniflow_state`, `list_tasks`, `read_task`,
    `read_knowledge`;
  - `start_task` in a project, without asking. The project's team does it,
    in its own channel. The task remembers the one it came from
    (`tasks.from_task_id`), whose thread hears how it ends; an agent no
    longer at work is not started again for that;
  - `check_plan` and `propose_plan`, which now know rooms too
    (`uniflow.room/v1`). The person applies a plan, as before.
- **Approvers**: the person may name who applies plans from Slack, by
  Slack user, as people change their names. While no one is named, anyone
  in the channel may. The web UI has no login, so it does not ask.

## Consequences

- A project marked as the control project becomes an ordinary one; its
  agents no longer plan.
- That a company agent changes no repository is what it is told, and that
  it is given none. Its env's tokens still reach what they reach: for more
  than that, give rooms an env with tokens that only read.
- Every agent's session lists the company agents' tools, though only
  theirs work, as the worker serves all runs the same.
- To come: notes taken from Slack and changes to knowledge, as plans; the
  `/uniflow` command and a message's own actions, which need the Slack app
  installed again.
