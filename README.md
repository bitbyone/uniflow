# uniflow

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/logo/dark.svg">
  <img src="docs/logo/light.svg" alt="uniflow" height="48">
</picture>

A self-hosted software factory. You talk to AI agents in Slack: one
project per channel, one thread for each thing to talk over or have done. The agents work in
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

On each machine that is to run agents:

1. Install [unibox](https://github.com/bitbyone/unibox) and set up an env
   whose kits include uniflow's, `docker.io/bitbyone/uniflow-kit:0.3.1`
   ([kit/](kit): the agents' ACP adapters and the way to the worker), such
   as
   [agent-sandboxes' `personal`](https://github.com/jantobola/agent-sandboxes):
   `unibox init <env repository>`. The worker drives agents over the
   [Agent Client Protocol](https://agentclientprotocol.com) (`unibox run
   --acp`): Claude Code, Codex, Copilot, opencode and Antigravity.
2. Register and start the worker. `register` prints what it found on the
   machine, as `uniworker check` does later:

   ```sh
   uniworker register http://<control plane>:8080
   uniworker start
   ```

On a phone the web UI installs as an app: on an iPhone, Safari → Share →
**Add to Home Screen**; on Android, Chrome → **Install app**, which wants
HTTPS (`tailscale serve --bg 8080` gives the machine one within the tailnet).

Then do the rest in the web UI:

1. **Workers:** approve the worker and set it up: the runner (`unibox` for
   real agents, `demo` for a scripted one to try things out), slots and
   the MCP addresses. Its card shows the envs it found and whether each
   has uniflow's kit.
2. **Settings:** the Slack app, created from uniflow's manifest
   ([docs/slack.md](docs/slack.md)), its tokens, and the Kroki address
   (`make kroki-up` runs Kroki locally).
3. **Projects:** each has a space of its own: an overview of its threads,
   costs and setup, its threads, its team (a lead persona and the others it
   hands work to) and its settings: a Slack channel, its repositories and
   one of the envs the workers have. **Personas:** the prompts, agents and
   models.
4. Write a message in the project's channel, or start a thread under
   **Threads**.

Everything the web UI sets is in PostgreSQL. `~/.config/uniflow` holds
only `uniflow.yaml` (address, database) and `token.key`, which seals the
secrets in the database. Without `database.url`, `uniflow start` runs
PostgreSQL in Docker (`uniflow-postgres`).

## Develop

```sh
make dev     # control plane and a worker from this checkout, configured under .dev/
make check   # lint, tests, web type-check (what CI runs)
make test-integration   # tests on real PostgreSQL (testcontainers)
```

With `make dev`, approve the worker *local* under **Workers**, set its
runner to `demo`, create a project, and start a thread.

To try real agents end to end on a machine with sbx and unibox, follow
[docs/testing-on-a-worker.md](docs/testing-on-a-worker.md).

## Repository

| Path | What |
| --- | --- |
| `cmd/uniflow`, `cmd/uniworker` | the control plane and the worker |
| `internal/` | the code, split into modules per [architecture](docs/architecture.md) |
| `web/` | the web UI (SvelteKit SPA, TanStack Query, Web Awesome), embedded in `uniflow` |
| `kit/` | uniflow's sbx kit, published to Docker Hub |
| `deploy/` | Kroki for local use, Dockerfile |
| `docs/` | [architecture](docs/architecture.md), [guidelines](docs/guidelines.md), [ADRs](docs/adr/), [testing on a worker](docs/testing-on-a-worker.md) |
