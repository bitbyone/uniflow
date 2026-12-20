# 0010. Agents collaborate in a thread, led by one of them

- Status: accepted in part by 0017
- Date: 2026-12-18

## Context

The MVP gives each Slack thread one task worked on by one agent. The
person wants a thread to be a piece of work that several agents do
together, such as an architect, an engineer and a reviewer, and to talk
to them in Slack. Some of the person's messages are for a particular
agent; others are for whoever should handle them. Some work starts from
the person, some from an agent watching the project's channel.

## Decision

- A thread is one piece of work, which is one task. Several agents take
  part in it, each one of the project's personas ([ADR 0011](0011-personas-are-archetypes-projects-have-instances.md))
  with its own run and job token.
- A thread starts in one of three ways:
  - The person writes in the project's channel. The project's
    **orchestrator** agent reads the message and starts a thread for it,
    or answers in the channel when no work is needed.
  - The person @mentions a persona in the channel, for example with a
    pull request's link for the reviewer. That starts a thread whose lead
    is the mentioned persona. The orchestrator stays out of it.
  - The orchestrator starts one itself.
- Every thread has a **lead** agent: the project's default lead, or the
  persona mentioned. The lead brings in other personas of the project as
  it needs them, splits the work and hands it over. The person can also
  bring in an agent with an @mention in the thread.
- Messages in the thread have a recipient: everyone, or one agent. A
  message that @mentions an agent goes to that agent. Any other message
  from the person goes to the lead, which passes it on. Each agent reads
  from its own cursor.
- Agents talk to each other with a tool next to `ask_human`, such as
  `send_message(to, text)`. Messages between agents are kept with the task.
- The Slack thread shows what matters to the person: questions, decisions,
  handoffs and results, each posted as the agent's persona. The whole
  conversation between agents is in the web UI.
- Each agent works in its own unibox task, on its own branch. Agents hand
  work over through branches, and the lead brings it together.
- Each project sets in the web UI how its threads work: the orchestrator
  persona, the default lead, which personas may take part, and how many
  agents may run at once, in a thread and in the project.

## Consequences

- The data model changes. A task has participants, runs belong to a
  participant, and messages get a sender and a recipient. Task states have
  to describe several agents at once, for example who is waiting for the
  person.
- An agent receives messages while it works. This is much simpler with
  an agent that runs without a terminal and gets each message as its
  next turn. That needs a unibox mode not built yet, so it comes first.
- The orchestrator is a long-lived agent per project. How it runs, and
  what it remembers between messages, is still open.
