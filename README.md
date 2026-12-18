# uniflow

A self-hosted software factory. You talk to AI agents in Slack: one
project per channel, one task per thread. The agents work in
[unibox](https://github.com/bitbyone/unibox) sandboxes on your own
machines, which are connected over Tailscale. They ask you when a decision
is needed and tell you when they are done. A web control plane is used for
monitoring, debugging and configuration.

> Status: early. The end-to-end loop works locally with a demo agent.
> Real agents (unibox runner) and Slack still need to be tried out on real
> machines.

## Try it locally

Needs Go 1.26, Node 22 with pnpm, and Docker.

```sh
make dev          # PostgreSQL + Kroki in Docker, server and a demo worker
make dev-memory   # the same without Docker: in-memory store, diagrams as source
```

Open http://localhost:8080 and start a task in the *demo* project. The demo
worker's scripted agent walks the task through the real loop: it updates
its status, posts a diagram, asks you a question, reads a message you send
while it works, and finishes.

## Run it for real

- **Server:** `uniflow-server` with `UNIFLOW_DATABASE_URL`,
  `UNIFLOW_WORKER_TOKEN`, `UNIFLOW_KROKI_URL`, and for Slack
  `UNIFLOW_SLACK_APP_TOKEN` and `UNIFLOW_SLACK_BOT_TOKEN` (Socket Mode;
  scopes `chat:write`, `chat:write.customize`, `channels:history`,
  `files:write`, `users:read`).
- **Worker** (each machine with unibox and tmux): `uniflow-worker` with
  `UNIFLOW_RUNNER=unibox`, `UNIFLOW_SERVER_URL=ws://<server>:8080/api/workers/connect`,
  `UNIFLOW_WORKER_TOKEN`, `UNIFLOW_SLOTS`, `UNIFLOW_ENVS`,
  `UNIFLOW_SSH_HOST`, and `UNIFLOW_MCP_LISTEN` (where agents reach the
  tools). The unibox env has to configure that MCP endpoint for its agents
  (see [ADR 0003](docs/adr/0003-mcp-job-token.md)).
- In the web UI, create a project: its Slack channel ID, repositories,
  unibox env and persona.

## Repository

| Path | What |
| --- | --- |
| `cmd/uniflow-server` | control plane: PostgreSQL, Slack, web UI, dispatch |
| `cmd/uniflow-worker` | runs on each worker machine: unibox runs, the agent's MCP tools |
| `internal/` | the code, split into modules per [architecture](docs/architecture.md) |
| `web/` | Svelte 5 SPA, embedded in the server |
| `deploy/` | Docker Compose for local dependencies, Dockerfile |
| `docs/` | [architecture](docs/architecture.md), [guidelines](docs/guidelines.md), [ADRs](docs/adr/) |

`make help` lists the rest: `make check` runs what CI runs, and `make
test-integration` runs the tests on real PostgreSQL.
