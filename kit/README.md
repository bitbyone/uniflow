# uniflow's kit

A [Docker Sandboxes](https://docs.docker.com/ai/sandboxes/) mixin kit that
gives a sandbox's agents uniflow's tools: the MCP server the `uniworker`
on the host serves at `host.docker.internal:7071`, named to Claude Code,
Codex and Copilot, and the network policy that reaches it. A worker runs
tasks in any unibox env whose kits include it:

```yaml
kits:
  - docker.io/bitbyone/uniflow-kit:0.1.0
```

A copy of this directory works too: the worker knows the kit by its
`provides: ["uniflow"]`. A sandbox made before the env had the kit gets
it once recreated (`unibox sandbox recreate <sandbox>`).

Released by pushing a tag `kit-v<version>` that matches `version:` in
`uniflow-kit.yaml`.
