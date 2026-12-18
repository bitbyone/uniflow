# 0012. Agents speak ACP, through unibox

- Status: accepted
- Date: 2026-12-18

## Context

Runs drive an interactive agent in a terminal (ADR 0004, ADR 0009): the
worker types into its TUI and reads its screen for the log. That is
fragile, it needs a terminal server, and it tells uniflow nothing about
tokens, context or cost. The person works through Slack and does not
attach to agents; `unibox resume` is enough for debugging. Starting
unibox is slow, so a process per turn would be too. The agents to support
are Claude Code, Codex, Copilot, opencode and Google's Antigravity, and the
person prefers a standard to a format of uniflow's or unibox's own.

The [Agent Client Protocol](https://agentclientprotocol.com) (ACP) is
JSON-RPC over stdio. Copilot (`copilot --acp --stdio`), opencode
(`opencode acp`), Antigravity (`agy acp`) and Gemini CLI speak it
natively. Claude Code and Codex speak it through adapters the ACP
project maintains (`claude-agent-acp` on the Claude Agent SDK, `codex-acp`
on Codex's app server). We tried Claude Code, Codex and Copilot: two
turns in one session each, with context use reported by all three, tokens
per turn by Claude and Copilot, and cost by Claude.

## Decision

- A run is an ACP session. `unibox run --spec … --acp` prepares the task
  as `unibox run` does, then starts the agent's ACP server in the sandbox
  and connects it to its own stdin and stdout. unibox passes ACP through
  and translates nothing.
- The worker is the ACP client, one process and one session per run:
  - `session/new` in the task's directory, naming uniflow's MCP server,
    so agents get the tools without the kit editing their settings;
  - the mode that asks nothing, where the agent has one, and every
    permission request allowed: the sandbox is the boundary;
  - the run's prompt, then each message from the task's thread, as
    turns. A message waits for the turn to end unless the agent queues
    prompts;
  - `usage_update` and each turn's usage kept with the run: context used
    and size, tokens, cost where the agent reports it;
  - after the worker restarts, `session/resume` or `session/load`.
- The adapters Claude Code and Codex need are in the sandbox through a
  kit. An agent that speaks ACP itself needs only its own kit.
- This replaces the terminal: once the ACP runner works, the Rex runner
  goes, with ADR 0009, and ADR 0004's typed notification.

## Consequences

- The protocol between server and worker changes: structured events and
  usage instead of screen lines.
- Tokens per turn are not yet in ACP's stable schema; Codex reports them
  only in `_meta`. Cost comes only from agents that know it.
- To try next: ACP through `sbx exec` in a real sandbox, with the agents'
  sign-in through sbx's proxy; Antigravity and opencode at all.
