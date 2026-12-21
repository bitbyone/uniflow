# 0006. Install, register, then configure everything in the web UI

- Status: accepted; where configuration is kept is superseded by [0021](0021-configuration-lives-in-postgresql.md)
- Date: 2026-12-18

## Context

Setting uniflow up through environment variables (runner, tokens, slots,
addresses) is error-prone, and it spreads configuration across machines.
The person wants to install it, start it, and do the rest by clicking.

## Decision

- Two binaries: `uniflow` (control plane) and `uniworker` (each machine
  that runs agents). `make install` puts both in `~/.local/bin`. Both run in
  the foreground for now.
- `uniflow start` reads `~/.config/uniflow/uniflow.yaml`. Without a
  `database.url`, it starts a PostgreSQL container (`uniflow-postgres`)
  itself and remembers the generated password.
- Configuration (settings, projects, personas, the worker registry) is the
  config store: YAML files in `~/.config/uniflow`, written by the web UI and
  readable by hand. State (tasks, messages, runs) stays in PostgreSQL.
  Either can be swapped later (PostgreSQL, git) behind the same ports.
- `uniworker register <url>` generates the worker's id and secret, saves
  them in `~/.config/uniflow/worker.yaml` and announces the worker. It
  appears in the web UI as pending until the person approves it.
  `uniworker start` connects with that credential.
- A worker's settings (runner, slots, MCP addresses, heartbeat; envs,
  agents and SSH host until ADR 0008 and 0009) are edited in the web UI, and the control plane
  pushes them to the worker (`configure`) when it connects and whenever
  they change.
- Slack tokens and the Kroki address are settings too. They take effect
  at once, and the API never returns a token.

## Consequences

- The protocol changes: `hello` carries only the worker's identity, and
  `configure` is new. `protocol.Version` becomes 2.
- Approval relies on the control plane being reachable only from the
  person's own network (Tailscale) until the web UI has authentication.
- Tokens are in a file readable only by the user (0600) on the control
  plane host.
