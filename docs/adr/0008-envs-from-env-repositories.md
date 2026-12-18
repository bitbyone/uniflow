# 0008. Envs come from env repositories

- Status: accepted
- Date: 2026-12-18

## Context

A project's runs need a unibox env: the sandbox definition its agents run
in. A team keeps those as `*.sbxenv.yaml` files in an env repository,
such as `jantobola/agent-sandboxes`. Typing an env's name into a project
works only on a machine where the person ran `unibox init` beforehand.
The person wants to pick the repository and the env in the web UI.

## Decision

- An env is configuration (`core/config`, `envs.yaml`): a name, the
  env repository's git URL, and the path of one sbxenv file in it.
  Projects pick one, and workers may be limited to some.
- The web UI finds the envs of a repository. The control plane makes a
  shallow clone with its own git and credentials and lists the sbxenv
  files in it (the `envrepo` adapter).
- `RunSpec` gains an optional `env_source` (repository and file), so the
  protocol is only extended. A unibox worker that does not know the env
  clones the repository under its run directory and runs `unibox env add`.
  An env that is not configured in uniflow is taken as set up by hand.
- The agents' side of uniflow, the MCP server and the network policy that
  reaches it, belongs to the env repository as a kit
  (`kits/uniflow` in agent-sandboxes), not to uniflow.

## Consequences

- A new worker needs no `unibox init` for the env, but its args and
  secrets are still the person's to give. `unibox run` asks for them in
  the tmux session the first time.
- A worker's clone of an env repository is not updated by uniflow.
  `unibox env update` or a fresh clone is for later.
- The control plane machine needs git, and access to the env
  repositories.
