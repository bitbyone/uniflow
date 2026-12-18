# 0010. Agents collaborate in a thread, led by one of them

- Status: proposed
- Date: 2026-12-18

## Context

The MVP gives each Slack thread one task worked on by one agent. The
person wants a thread to be a piece of work that several agents do
together, such as an architect, an engineer and a reviewer, and to talk
to them in Slack. Some of the person's messages are for a particular
agent; others are for whoever should handle them.

## Decision

- A thread is still one task. Several agents take part in it, each with
  its own persona, run and job token.
- Every task has a **lead** agent. It reads the request, brings in other
  personas as it needs them, splits the work and hands it over. The person
  can also bring in an agent with an @mention.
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

## Consequences

- The data model changes. A task has participants, runs belong to a
  participant, and messages get a sender and a recipient. Task states have
  to describe several agents at once, for example who is waiting for the
  person.
- An agent receives messages while it works. This is much simpler with
  an agent that runs without a terminal and gets each message as its
  next turn. That needs a unibox mode not built yet, so it comes first.
- Open: how the lead chooses personas (from the project's personas, or
  any); limits on how many agents work at once; whether a message the
  person sends to the channel, outside any thread, goes to a channel
  orchestrator. The channel orchestrator stays in "Not decided yet".
