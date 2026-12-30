# 0038. In Slack, a thread's state is a reaction

- Status: accepted
- Date: 2026-12-30

## Context

uniflow kept one status message in each Slack thread: waiting, working,
done, with a button to close the thread ([ADR 0005](0005-slack-talks-web-ui-operates.md)).
So every message had an answer at once that said nothing, before the
agent's own, and the channel counted it as a reply.

## Decision

- **The state is uniflow's reaction** on the thread's first message, which
  the channel shows, and on the last message a person wrote. A message
  before that keeps how it ended. In a room, a thread people began
  themselves has none on its first message.
- **A person's cross ends the thread**, on its first message or on one a
  person wrote. On what an agent said it is an opinion, and ends nothing.
- **uniflow says only what a reaction cannot:** why a thread failed, and
  a flow's questions. That a thread was closed or waits for another worker
  is in the web UI, as is what the agent says it is doing.
- An agent at work is `:uniflow-working:` where the workspace has it, as
  only a workspace's own emoji move, else a gear.
- What was shown is kept in memory. After a restart uniflow takes off all
  it could have left.

## Consequences

- A thread holds only what people and agents say.
- The app needs `reactions:write`, `reactions:read` and the event
  `reaction_added`: one installed before has to be changed and reinstalled,
  and until then Slack shows no state at all.
- There is no button to close a thread; the cross and the web UI do it.
