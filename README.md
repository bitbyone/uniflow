# uniflow

A self-hosted software factory. You talk to AI agents in Slack: one
project per channel, one task per thread. The agents work in
[unibox](https://github.com/bitbyone/unibox) sandboxes on your own
machines, which are connected over Tailscale. They ask you when a decision
is needed and tell you when they are done. A web control plane is used for
monitoring, debugging and configuration.

> Status: early. The end-to-end loop works locally with the demo runner.
> Real agents (unibox runner) and Slack still need to be tried out on real
> machines.

## Install and run

Needs Go 1.26, Node 22 with pnpm, and Docker (for PostgreSQL, unless you
point uniflow at your own).

```sh
git clone https://github.com/bitbyone/uniflow && cd uniflow
make install                       # uniflow and uniworker → ~/.local/bin

uniflow start                      # control plane and web UI → http://localhost:8080
```

On each machine that is to run agents (unibox, tmux):

```sh
uniworker register http://<control plane>:8080
uniworker start
```

Then do the rest in the web UI:

1. **Workers:** approve the worker and set it up: the runner (`unibox` for
   real agents, `demo` for a scripted one to try things out), slots,
   envs, SSH host and the MCP addresses.
2. **Settings:** the Slack app, created from uniflow's manifest
   ([docs/slack.md](docs/slack.md)), its tokens, and the Kroki address
   (`make kroki-up` runs Kroki locally).
3. **Envs:** an env repository's git URL, and which of its
   `*.sbxenv.yaml` envs the runs use. Its agents reach uniflow's tools
   through a kit like
   [agent-sandboxes' `kits/uniflow`](https://github.com/jantobola/agent-sandboxes/tree/main/kits/uniflow).
4. **Projects:** a Slack channel, its repositories, the env and the
   persona. **Personas:** the prompts and agents.
5. Write a message in the project's channel, or start a task under
   **Tasks**.

Configuration is in `~/.config/uniflow`: `uniflow.yaml` (address,
database), and the YAML files the web UI writes. Without `database.url`,
`uniflow start` runs PostgreSQL in Docker (`uniflow-postgres`).

## Develop

```sh
make dev     # control plane and a worker from this checkout, configured under .dev/
make check   # lint, tests, web type-check (what CI runs)
make test-integration   # tests on real PostgreSQL (testcontainers)
```

With `make dev`, approve the worker *local* under **Workers**, set its
runner to `demo`, create a project, and start a task.

## Repository

| Path | What |
| --- | --- |
| `cmd/uniflow`, `cmd/uniworker` | the control plane and the worker |
| `internal/` | the code, split into modules per [architecture](docs/architecture.md) |
| `web/` | the web UI (SvelteKit SPA, TanStack Query, Web Awesome), embedded in `uniflow` |
| `deploy/` | Kroki for local use, Dockerfile |
| `docs/` | [architecture](docs/architecture.md), [guidelines](docs/guidelines.md), [ADRs](docs/adr/) |
