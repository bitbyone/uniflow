# 0008. Envs are set up on the worker's machine, and uniflow's kit marks them

- Status: accepted, amended by 0013
- Date: 2026-12-18

## Context

A run needs a unibox env whose agents can reach uniflow's tools. Setting
an env up takes the person on that machine: `unibox init` signs in to sbx
and asks for tokens, some of them through a browser. Doing it from the
web UI would send credentials through the control plane, or leave a run
waiting at a prompt nobody sees. Only the machine knows which envs it has.

## Decision

- The person sets the machine up: unibox, its envs, Rex (ADR 0009).
  uniflow does not add envs or keep a list of them.
- uniflow publishes a kit, `docker.io/bitbyone/uniflow-kit` (`kit/`), with
  the MCP server for every agent and the network policy that reaches the
  worker. Any env whose kits include it, or a copy of it in a directory
  (known by `provides: ["uniflow"]`), is one runs can go to.
- The worker reports its machine in `hello` and every heartbeat (looked at
  again every minute): unibox's and Rex's versions, each env with the kit
  its files name and the agents its sandboxes have, and the problems in
  the way. `uniworker register` and `uniworker check` print the same.
- A run goes to a worker whose machine has the project's env with the kit
  and the run's agent. A worker's settings no longer list envs or agents.
  The demo runner needs neither.
- `protocol.Version` becomes 3: settings lose `envs`, `agents` and
  `ssh_host`.

## Consequences

- A project picks its env from those the workers report, in the web UI.
  An env no worker reports leaves its runs queued.
- The machine's status is live, not stored: an offline worker reports
  nothing.
- The kit is released on its own, by a tag `kit-v<version>`. Its MCP port
  is fixed at the worker's default, 7071.
