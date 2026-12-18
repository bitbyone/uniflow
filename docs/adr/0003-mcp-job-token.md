# 0003. Agents reach uniflow through MCP on the worker, with a job token argument

- Status: accepted
- Date: 2026-12-18

## Context

An agent in a unibox sandbox has to report status, ask the person, read
the person's messages and post diagrams, without holding any real
credential. The agents differ (Claude, Codex, Copilot, opencode), and each
configures MCP its own way, usually only once at start. unibox clones the
repository inside the sandbox, so the worker cannot place a per-job config
file there.

## Decision

- The worker serves one MCP endpoint (streamable HTTP) for all runs.
  uniflow's unibox env configures it once for its agents.
- Every tool takes `job_token`, which the agent gets in its prompt. The
  worker accepts the token only while its run is on that worker, and it
  forwards calls with the run id, never with the token.

## Consequences

- No per-run agent configuration, and it works with any harness that speaks MCP.
- The token is in the agent's context. That is acceptable, since it is scoped and short-lived.
- To verify: how a sandbox reaches the worker. `UNIFLOW_MCP_PUBLIC_URL`
  is the address agents are told to use.
