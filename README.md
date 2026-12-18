# uniflow

A self-hosted software factory. You talk to AI agents in Slack: one
project per channel, one task per thread. The agents work in
[unibox](https://github.com/bitbyone/unibox) sandboxes on your own
machines, which are connected over Tailscale. They ask you when a decision
is needed and tell you when they are done. A web control plane is used for
monitoring, debugging and configuration.

> Status: early. The architecture and the first end-to-end loop are being
> built.

## Repository

| Path | What |
| --- | --- |
| `cmd/uniflow-server` | control plane: PostgreSQL, Slack, web UI, dispatch |
| `cmd/uniflow-worker` | runs on each worker machine: unibox runs, the agent's MCP tools |
| `internal/` | the code, split into modules per [architecture](docs/architecture.md) |
| `web/` | Svelte 5 SPA, embedded in the server |
| `deploy/` | Docker Compose for local runs |
| `docs/` | [architecture](docs/architecture.md), [guidelines](docs/guidelines.md), [ADRs](docs/adr/) |

## Docs first

[`docs/architecture.md`](docs/architecture.md) holds the few hard rules
and the module map. [`docs/guidelines.md`](docs/guidelines.md) holds the
conventions. Decisions are recorded in [`docs/adr/`](docs/adr/).
