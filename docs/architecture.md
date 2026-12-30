# Architecture

The rules that hold uniflow together. They are kept short on purpose:
anything not written here is left to judgment and the
[guidelines](guidelines.md). A change that breaks a rule changes this
file in the same pull request and comes with an ADR.

## What it is

A person talks to AI agents in Slack: one project per channel, and a
thread for each thing to talk over or have done. Agents run in [unibox](https://github.com/bitbyone/unibox)
sandboxes on the person's machines, ask when they need a decision, and say
when they are done. A web UI is used for monitoring, debugging and
configuration.

```mermaid
flowchart LR
    Slack -- Socket Mode --> Server
    Web[Web UI] -- REST + SSE --> Server
    Server[uniflow] --- DB[(PostgreSQL: configuration and state)]
    Server -- git, read-only --> Repos[repositories with skills and documents]
    Server -- "MCP, with the person's sign-in" --> MCP[MCP servers]
    Server -- Kroki --> PNG[diagrams]
    Server <== WebSocket + JSON, Tailscale ==> Worker[uniworker]
    Worker -- "ACP over unibox run --acp" --> Agent
    Agent -- "MCP tools + job token" --> Worker
```

## Rules

1. **Two binaries meet only in `internal/protocol`.** `internal/server/...`
   and `internal/worker/...` never import each other. The protocol is only
   ever extended. A breaking change bumps `protocol.Version`.
2. **The domain is in slices, and adapters wrap it.** Each slice under
   `internal/server/core/` owns its types, its rules and the ports it
   needs. Slices never import adapters, and adapters never import each other.
   Only `internal/server/app` wires things together.
3. **Slices form a DAG, lower to higher:** `config`, `projects`, `fleet`,
   `knowledge`, `mcps` → `blocks` →
   `threads` → `plans` → `runs`. A lower slice that has to trigger a higher one
   declares a hook interface, and the higher one implements it.
4. **Configuration and state live in PostgreSQL.** Settings, personas,
   projects, the worker registry, the tokens handed to the workers and the
   sign-ins to MCP servers (both sealed by `token.key`) are tables beside threads, messages and runs,
   which refer to them by foreign keys; one transaction changes both
   ([ADR 0021](adr/0021-configuration-lives-in-postgresql.md)). The
   machine keeps only `uniflow.yaml` and `token.key`. Git and unibox own repositories and
   branches, and uniflow does not reach into either; it only reads the
   repositories skills and documents come from, and keeps what it read
   ([ADR 0022](adr/0022-skills-and-knowledge-are-given-to-personas-and-teams.md)). A worker's machine
   owns its envs; the worker reports them ([ADR 0008](adr/0008-envs-are-the-workers-machine.md)).
5. **Nothing in a sandbox holds a real credential.** An agent gets only
   its job token, which is valid for its own run, for the uniflow tools
   and for the MCP tools the person allowed that run. Calls to MCP servers
   go through uniflow, which alone holds the sign-in to them and refuses
   every other tool
   ([ADR 0023](adr/0023-agents-use-mcp-servers-through-uniflow.md)). No agent changes uniflow's configuration: company
   agents propose plans, which the person applies
   ([ADR 0020](adr/0020-agents-plan-uniflows-configuration-the-person-applies.md)). They work in rooms, channels outside the
   projects, see all of uniflow and start threads in its projects
   ([ADR 0029](adr/0029-company-agents-work-in-rooms.md)).
6. **Everything is configured in the web UI** and takes effect without a
   restart: Slack, Kroki, projects, personas, and each worker's settings,
   which the control plane pushes to it. A worker keeps only its server
   address and credential. No environment variables. unibox, its envs and
   Rex are set up on the machine; the tokens its envs need and its agents'
   sign-ins are set from the web UI, and the machine keeps them
   ([ADR 0013](adr/0013-the-web-ui-sets-the-workers-machines-up.md)).
   A persona's agent, model and effort are chosen from what the workers'
   agents offer ([ADR 0016](adr/0016-workers-say-what-their-agents-offer.md)).
7. **It all runs locally.** `make install`, `uniflow start`, `uniworker
   register` and `uniworker start` run the whole system. With a worker set
   to the `demo` runner it needs no Slack, no unibox and no LLM.
8. **Tests are fast and state behaviour.** They read as a contract of
   what the system does. External services sit behind ports and are
   faked: an in-memory store, a fake gateway or Slack. A few integration
   tests (build tag `integration`, testcontainers) cover the real
   adapters, such as PostgreSQL.

`internal/archtest` checks rules 1–3 on every `go test ./...`; tests may use
`memstore` from anywhere.

## Modules

| Path | Owns |
| --- | --- |
| `internal/protocol` | server ↔ worker messages, job spec, agents' tools with what is said of them |
| `internal/server/core` | shared kernel: errors, live events, `Publisher`, transactions |
| `core/config` | control plane settings (Slack, Kroki), personas and the pictures uploaded for them (ADR 0031), the texts uniflow itself tells agents (ADR 0027) |
| `core/projects` | projects: Slack channel, repositories, unibox env, lead and team, flows; rooms, a channel and its company agents (ADR 0029) |
| `core/knowledge` | skills and documents: their sources and updates, what a run whose blocks give them gets, what each run got (ADR 0022); what texts mention and documents link to (ADR 0030) |
| `core/mcps` | MCP servers: the sign-in to each, which of their tools agents may use, what a run whose blocks give them gets, and with which tools (ADR 0023, ADR 0024) |
| `core/blocks` | what personas are told and given: texts, skills, documents, MCP servers and groups of them, placed at the company, a persona, a project and a persona in a project, turned off or replaced below (ADR 0028); the placeholders in texts and their values (ADR 0032) |
| `core/plans` | uniflow's configuration as plans: checked, proposed, applied (ADR 0020) |
| `core/fleet` | worker registry: registration, approval, settings; live status, metrics and machine; the tokens handed to the workers, the agents' sign-ins, what each machine lacks |
| `core/threads` | threads: their messages and attachments, open questions, closing |
| `core/runs` | agent runs: queue, dispatch, prompt, the preview of what a persona is given and the tokens it takes (ADR 0025), tool calls, message delivery, what goes on everywhere now (ADR 0037), the MCP servers each run got and its calls to them |
| `internal/server/store` | `postgres` (configuration and state), `memstore` (both, in memory, for tests); `sealed` seals the secrets kept with `token.key`; `files` imports the YAML files of an earlier uniflow once; `localdb` starts a PostgreSQL container when no database is configured |
| `internal/server/hub` | worker WebSocket connections, dropping one that no longer answers |
| `internal/server/bus` | in-process live events (SSE, Slack) |
| `internal/server/api` | REST, SSE, the embedded SPA |
| `internal/server/slack` | Slack adapter: thread ↔ Slack thread, persona posts, buttons, how a thread stands as reactions, a cross that ends it (ADR 0038); makes the personas' own Slack apps (ADR 0033) |
| `internal/server/gitrepo` | reads the repositories skills and documents come from, with the machine's git |
| `internal/server/mcpclient` | speaks to MCP servers, signs in to them with OAuth, searches the public MCP registry |
| `internal/server/render` | Kroki client |
| `internal/server/app` | wiring, lifecycle, applying settings changes |
| `cmd/uniflow`, `cmd/uniworker` | the two binaries and their commands |
| `internal/worker/bridge` | connection to the server, settings it pushes, heartbeat, run lifecycle |
| `internal/worker/toolserver` | MCP endpoint for agents: uniflow's tools and, passed on to the server, those of the run's MCP servers; job token check |
| `internal/worker/runner` | `unibox` (an ACP session, [ADR 0012](adr/0012-agents-speak-acp.md)) and `demo` runners |
| `internal/worker/acp` | a client of the Agent Client Protocol, as much as a run needs |
| `internal/worker/machine` | what the machine has for runs: unibox and its envs with uniflow's kit, the tokens each needs; keeping a token through unibox |
| `internal/worker/signin` | whether an env's agents are signed in, and an agent's sign-in run in a terminal for the web UI |
| `internal/worker/offers` | the models and efforts an env's agents offer a run, asked over ACP |
| `internal/worker/metrics` | host CPU, memory, disk |
| `internal/e2e` | the end-to-end test: server, worker, MCP and demo agent in one process; and the web UI in browsers (`web/test`) |
| `kit/` | uniflow's sbx kit: the ACP adapters for Claude Code and Codex, and the network policy that reaches the worker |
| `web/` | the web UI: SvelteKit SPA with TanStack Query and Web Awesome ([ADR 0007](adr/0007-web-ui-stack.md)), with its own tokens and components ([ADR 0026](adr/0026-the-web-ui-has-a-design-system.md)), embedded with `//go:embed` |

## How a thread goes

A *thread* is a conversation of people and agents, with the work done in it.
Each time an agent is started in one is a *run*, and each time it is given
something to answer within a run is a *turn*; the person is shown the agents,
not these. A *task* of unibox is the sandboxed directory of one run
([ADR 0036](adr/0036-tasks-are-called-threads.md)).

1. A top-level message in a project's channel (or *New thread* in the web UI)
   creates a thread. Later an orchestrator agent will decide what such a
   message is.
2. `runs` queues a run of the thread's lead (the project's, or the persona
   of its team the first message names) and dispatches it to a
   worker with free capacity whose machine has the project's env with
   uniflow's kit. The worker runs `unibox run --spec … --acp`: a fresh
   unibox task, with the project's repositories cloned, in the project's
   env, whose agent the worker drives over ACP, the run's prompt its first
   turn. How far the start is, the worker tells step by step
   ([ADR 0037](adr/0037-the-web-ui-says-what-goes-on-and-what-is-waited-for.md)).
   The prompt is the persona's blocks in order, the company's, its
   own, the project's and its own in the project
   ([ADR 0028](adr/0028-what-agents-get-is-composed-of-blocks.md)). The
   skills and documents they give are put beside the repositories first,
   and the prompt says where
   ([ADR 0022](adr/0022-skills-and-knowledge-are-given-to-personas-and-teams.md)).
   The MCP servers they give are in the agent's session, as addresses
   on the worker. All of it is put together in one place, which also shows
   it to the person beforehand, with the tokens it takes
   ([ADR 0025](adr/0025-a-person-sees-all-a-persona-is-given.md)).
   What uniflow itself says in it is texts the person can read and change
   ([ADR 0027](adr/0027-what-uniflow-tells-agents-is-the-persons-to-change.md)).
   The lead's runs work on the thread's branch, `uniflow/thread-<id>`,
   another persona's on `uniflow/thread-<id>-<persona>`; the worker makes
   one from the base branch when the forge has none yet (ADR 0015).
   The lead hands work to the project's team with `delegate`, each
   persona in runs of its own, and they write with `send_message`; a
   persona's `finish` goes back to the lead, the lead's ends the thread
   ([ADR 0017](adr/0017-a-team-works-a-task-led-by-one-persona.md)).
3. The agent works and reports through tools: `update_status`,
   `ask_human` (which blocks until answered, and offers answers as
   buttons, with what each means where the agent says; ADR 0014),
   `read_messages`,
   `render_and_post_diagram`, `post_image` (a picture's file, which the
   worker reads in the sandbox; [ADR 0034](adr/0034-agents-post-pictures-from-their-sandbox.md)),
   `open_attachment` (a file of the thread, which the worker puts beside the
   repositories; [ADR 0035](adr/0035-people-send-agents-files.md)), `delegate`, `send_message`, `finish`.
   A project's flow, if the thread runs one, sets instead whose step comes
   when, by each step's outcome, with bounded loops and the person's
   answers between ([ADR 0019](adr/0019-projects-run-flows-and-personas-remember.md)).
   Every step of a thread, its messages, runs, tool calls and turns, is
   kept as an event of it, which the web UI draws as the personas'
   collaboration ([ADR 0018](adr/0018-a-task-keeps-the-steps-it-went-through.md)).
4. Messages in the thread go to the running agent they are for:
   the persona one names, else the lead. The server pushes
   them to the worker, the worker tells the agent in its next turn, and the
   agent reads them with `read_messages`. Within a turn, every other
   tool's result says that messages wait, and `finish` is refused until
   they are read. A reply while a question is open answers it.
5. The thread ends when the agent calls `finish`, or when the person closes
   it. The worker then ends the session and removes the unibox task. A new
   message in a finished thread starts a fresh run.

Thread states: `QUEUED → RUNNING ⇄ WAITING_HUMAN → DONE | FAILED`; a new message
reopens a `DONE` or `FAILED` thread
(`core/threads/state.go`).

## Not decided yet

Kept here until each one gets an ADR: several agents in one thread, led
by one of them, started by a project's orchestrator or by the person
(proposed in [ADR 0010](adr/0010-agents-collaborate-in-a-thread.md));
agents adding to a project's knowledge base (proposed in
[ADR 0011](adr/0011-personas-are-archetypes-projects-have-instances.md));
an agent for managing projects; workflow graphs; routing by usage
limits; resuming idle sessions; timeouts; web UI authentication (until
then it is reachable over Tailscale only, but for the pictures at
`/avatars`, ADR 0031); a state store other than PostgreSQL (git); running as a service and
automatic deployment.
