# 0004. Agents run interactively in tmux; messages are pushed, then read with a tool

- Status: superseded by 0012 (tmux by 0009 before)
- Date: 2026-12-18

## Context

unibox already clones repositories, creates branches, isolates the agent
and starts the right harness. The person's thread messages must reach a
running or waiting agent promptly, and the person wants to be able to attach
to a session.

## Decision

- Each run is a fresh unibox task: the worker writes a `unibox.run/v1`
  spec and runs `unibox run --spec` in a detached tmux session
  `uniflow-<run>`. The worker does no git work itself.
- A new thread message goes from the server to the worker
  (`deliver_message`). The worker notifies the agent by typing one short
  line into its session, and the agent fetches the content with
  `read_messages`. The content itself never goes through the keyboard.
- The run ends when the agent calls `finish` or the person closes the task.
  The worker then kills the tmux session and removes the unibox task. The
  spec says `rm: false`, so that the task survives a session that ends early
  and can later be resumed.
- A `demo` runner implements the same interface with a scripted MCP client,
  for local runs and tests.

## Consequences

- A worker machine needs unibox, sbx, tmux and uniflow's unibox env.
- Attaching: `ssh <worker> -t tmux attach -t uniflow-<run>`.
- The notification line is harness-neutral, but it depends on the agent's
  TUI accepting typed input while it works. Verify this per agent.
