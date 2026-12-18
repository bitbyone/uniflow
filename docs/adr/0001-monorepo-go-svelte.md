# 0001. One Go monorepo with an embedded Svelte SPA

- Status: accepted; its web UI part is superseded by 0007
- Date: 2026-12-18

## Context

uniflow has a control plane, a worker daemon, an agent-facing tool server
and a web UI. They share a wire contract and evolve together, and one
person develops them, with help from agents.

## Decision

- One repository, one Go module (`github.com/bitbyone/uniflow`), binaries in
  `cmd/`, code in `internal/`.
- The web UI is a Svelte 5 SPA built with Vite into `web/dist` and
  embedded in `uniflow-server` with `//go:embed`, with an SPA fallback
  handler. Deployment is a single binary plus PostgreSQL.
- Module boundaries are written down in `docs/architecture.md` and
  enforced by `internal/archtest` and golangci-lint.

## Consequences

- Changes to the protocol touch server and worker in the same commit.
- Deploying server and worker separately still needs a protocol
  version check (`protocol.Version` in `hello`).
- The server build needs the web build first (`make build` does both).
