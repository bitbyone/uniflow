# uniflow's kit

A [Docker Sandboxes](https://docs.docker.com/ai/sandboxes/) mixin kit for
the sandboxes uniflow runs tasks in:

- the [Agent Client Protocol](https://agentclientprotocol.com) adapters
  for Claude Code (`claude-agent-acp`) and Codex (`codex-acp`), as single
  binaries on the sandbox's own `claude` and `codex`. Copilot, opencode
  and Antigravity speak ACP themselves;
- the network policy that lets agents reach uniflow's tools, which the
  `uniworker` on the host serves at `host.docker.internal:7071` and names
  to each session.

A worker runs tasks in any unibox env whose kits include it:

```yaml
kits:
  - docker.io/bitbyone/uniflow-kit:0.2.0
```

A copy of this directory works too: the worker knows the kit by its
`provides: ["uniflow"]`. A sandbox made before the env had the kit gets
it once recreated (`unibox sandbox recreate <sandbox>`).

Released by pushing a tag `kit-v<version>` that matches `version:` in
`uniflow-kit.yaml`.
