# 0023. Agents use MCP servers through uniflow

- Status: accepted
- Date: 2026-12-24

## Context

Agents need the services the work is about: the issue tracker, the
design, the documentation. Those offer MCP servers, which want a sign-in,
and offer tools that read beside tools that change and delete. The person
wants to say in one place who gets which server, as with skills
(ADR 0022). An agent reads text strangers wrote, so it must not hold the
sign-in, nor reach a tool the person did not mean it to have.

## Decision

- `core/mcps` keeps a **registry** of servers, of every project or of one,
  and **assignments** as in ADR 0022: to a persona everywhere, to a
  project's team, or to a persona in one project. A server is added by its
  URL or found in the public MCP registry.
- **Calls go through uniflow**: agent → worker → uniflow → MCP server. The
  agent has its job token, the worker its own credential; only uniflow has
  the sign-in, a token for a header or OAuth, sealed in PostgreSQL, and
  only it refreshes it.
- **The person allows tools, one by one.** What is allowed is the tool as
  they saw it: its hash covers its name, description and arguments. A tool
  that is new, or changed since, is not given until they look at it.
  uniflow refuses calls to any other tool, whatever the agent was told.
- **Allowed is allowed**: no question at each call, for tools that write
  too. A person asked every minute stops reading.
- A run's servers are fixed when it is dispatched (`run_mcp`), so giving or
  taking one away applies from the next run. A tool no longer allowed, or
  a server removed, is refused at once.
  Every call is an event of its task.
- **Only remote servers**, over streamable HTTP. One started by a command
  runs code of its own beside uniflow's secrets; it needs a sandbox, and a
  decision of its own.
- Not `sbx mcp`: it attaches a server to a sandbox, so to every task of an
  env, whoever works on it.

## Consequences

- Extends ADR 0022 to services; the web UI has both in one place.
- An allowed tool can still be misused by an agent that was misled. What
  is read-only is marked, as the server claims it.
- Each call opens a session with the server and ends it, so servers that
  keep state between calls do not work well.
- OAuth needs a server that registers clients on its own. One that does
  not is used with a token.
- Results pass through uniflow, and are cut in the task's events.
