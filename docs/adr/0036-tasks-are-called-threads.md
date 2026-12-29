# 0036. Tasks are called threads

- Status: accepted
- Date: 2026-12-29

## Context

What uniflow called a *task* began with any message in a channel, a mere
question too; it was reopened by the next message after it was done. That
is a conversation. The word was also unibox's, for the directory of a
single run, and it is wanted for what it says: a piece of work described
beforehand, which agents split, refer to and hand to each other.

The page of one also showed the person each run, with its turns and tokens
and a command to enter its sandbox, which is gone once the run has ended.
An agent asked three things looked like three agents.

## Decision

- What was a task is a **thread**, everywhere: in the web UI, the API, the
  code, the database and what agents are told. Their tools are
  `list_threads`, `read_thread` and `start_thread`, a plan's step is
  `uniflow.thread/v1`, and a flow's text has `.Thread`.
- **Task is kept free** for the piece of work, which will be a thing of its
  own with an ADR of its own. A thread will be where one is worked on.
- **unibox's tasks keep their name** where the worker speaks to unibox.
- **A thread's branch is `uniflow/thread-<id>`.** Those begun before keep
  `uniflow/task-<id>`, which the thread remembers, as their work is there.
- **A thread shows its agents, not runs.** Each is there once, with how it
  stands and what it cost in all; opened, it says what came of each start,
  and leads to its log. Turns and tokens are not shown, how full its memory
  is only when it is nearly full, and the way into its sandbox only while
  there is one.

## Consequences

- Addresses with `/tasks` lead to the threads, as links to them were sent.
  The API's do not: only the web UI and the worker use it, and they are
  installed together.
- Steps kept before name the tools as they were called then.
- Instructions a person wrote may still say *task*. They are theirs;
  agents understand them, and the word will fit again.
- Earlier ADRs say *task* for what is a thread.
