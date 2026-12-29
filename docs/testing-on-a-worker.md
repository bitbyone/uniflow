# Testing on a worker

A runbook for trying uniflow end to end on a real machine: unibox, sbx,
the agents over ACP ([ADR 0012](adr/0012-agents-speak-acp.md)), and
Slack. It is written for a person, or a coding agent the person runs on
that machine, taking over from work done where no sandbox could be
started. Here the machine is the worker and the control plane at once.

## Before you start

- **For an agent doing this:** read [AGENTS.md](../AGENTS.md) and the
  [architecture](architecture.md) first.
  - **Secrets are never yours to read.** Never print a token, a
    keychain entry, sbx's secret store or an auth file. unibox's
    AGENTS.md has the rule in full.
  - Changes go in through pull requests, as in the rest of the repo.
  - Keep test threads small: every agent runs on the person's
    subscriptions.
- **What the machine needs:**
  - Docker with sbx 0.51.0 or newer, signed in;
  - Go 1.26, Node 22 with pnpm, git, and gh;
  - the agents' sign-ins, as their kits set them up (`unibox init` asks).

## 1. Install unibox and uniflow from main

```sh
git clone https://github.com/bitbyone/unibox && (cd unibox && make install)
git clone https://github.com/bitbyone/uniflow && (cd uniflow && make install)
unibox version && uniworker version
```

Both go to `~/.local/bin`. `unibox run --acp` needs the unibox from main
(not yet in a release).

## 2. An env with uniflow's kit, from this checkout

The kit (`kit/`) need not be on Docker Hub to try it. An env may name it
as a directory, and sbx builds it.

1. **Set up the env.** If it is not set up yet, run
   `unibox init https://github.com/jantobola/agent-sandboxes`.
2. **Add the kit.** An env merges its sbxenv files in order, and their
   kits add up. Put this file beside the env's own, with the path made
   absolute:
   ```yaml
   # ~/uniflow-kit.sbxenv.yaml
   kits:
     - /path/to/uniflow/kit
   ```
   Then run:
   ```sh
   unibox env add personal <the env's personal.sbxenv.yaml> ~/uniflow-kit.sbxenv.yaml
   ```
   - If sbx refuses a file of kits alone, copy `personal.sbxenv.yaml`
     instead and add the kit to the copy.
   - Use agent-sandboxes' main for this, not its `uniflow-kit` branch,
     whose `kits/uniflow` is an older kit that also provides `uniflow`.
3. **Rebuild the sandbox:** `unibox sandbox recreate personal`.
4. **Check that the worker sees the kit:** `uniworker check` should print
   `env personal: kit /path/to/uniflow/kit`.

### Check ACP alone, before uniflow

Send one `initialize` to each agent's ACP server through unibox. Each
should answer one line of JSON with `"protocolVersion":1`:

```sh
for agent in claude codex copilot; do
  (printf '%s\n' '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":1,"clientCapabilities":{}}}'; sleep 15) |
    unibox run --bare --task "acp-probe-$agent" --rm --acp -e personal --agent "$agent" 2>/dev/null | grep '"id":1'
done
```

- The `sleep` keeps the input open: codex-acp exits at its end without
  answering.
- Read the whole output, not with `head`: unibox stopped by a closed
  pipe leaves the task behind, which `--rm` would have removed.

**What can go wrong:**
- `acp_missing`: the sandbox lacks the adapter, so the kit is not in
  the sandbox. Recreate the sandbox.
- **Claude:**
  - The kit runs the sandbox's own `claude` when it is 2.1.327 or newer.
    Otherwise it runs the Claude Code that comes with the adapter, at
    `/opt/uniflow/acp/claude`.
  - Whether that second one is signed in through sbx's proxy is
    **untried**.
- **Codex** runs on the sandbox's `codex`.

## 3. Control plane and worker

```sh
uniflow start        # PostgreSQL in Docker, web UI at http://localhost:8080
uniworker register http://localhost:8080
uniworker start      # in another terminal
```

In the web UI:

1. **Workers.** Approve the worker. Its card should list `personal`
   with its agents and no warning. Set the runner to `unibox` and leave
   the MCP addresses as they are:
   - it listens on `127.0.0.1:7071`;
   - sandboxes reach it at `http://host.docker.internal:7071/mcp`, which
     the kit's network policy allows.
2. **Projects.** Create a project with env `personal`. Give it a
   repository you can throw changes at, and its base branch.
3. **Personas.** The persona's agent decides which agent a thread gets.
   Make one persona per agent you test, or change one between tests.

## 4. The tests

For each agent, start a thread under **Threads** with this text:

> This is a test of the pipeline, not real work: do not change anything.
> Call update_status with "testing ACP", then ask_human whether to finish
> with the options Yes and No, and when answered call finish with a
> one-line summary.

Answer the question in the web UI. **Pass:**

- the run's log shows `[tool] update_status`, `[tool] ask_human` and
  `[tool] finish`;
- the thread ends `DONE`;
- the run shows its usage: turns, tokens and context. Cost appears only
  where the agent reports it; so far only Claude does.

| Agent | What it needs | Tried before |
|---|---|---|
| claude | uniflow's kit | outside sbx, end to end |
| codex | uniflow's kit | outside sbx, ACP alone |
| copilot | the env's Copilot kit (`copilot --acp`) | outside sbx, ACP alone |
| opencode | a kit that runs opencode (`opencode acp`) | no |
| agy (Antigravity) | a kit that runs `agy` 1.5 or newer, signed in (`agy acp --login`) | no |

Then, with Claude:

1. **Real work:** ask for a small change in the project's repository.
   The run creates branch `uniflow/thread-<id>`, commits and pushes it.
2. **A message while it works:** write in the thread while the agent is
   on a turn. The message waits for the turn to end, then the agent
   calls `read_messages`.
3. **A new run on the same branch:** write in a finished thread. It
   reopens, and a fresh run continues on the same branch.
4. **Closing a thread:** close a running thread. The session stops, and
   `unibox task ls` no longer lists `uf-<thread>-<run>`, unless it holds
   unpushed work.

## 5. Slack

1. In **Settings**, use *Create the Slack app*, install it, and enter
   both tokens ([slack.md](slack.md)).
2. Invite the app to a channel and give the project that channel's ID.
3. A message in the channel becomes a thread. The agent's
   question has buttons. A reply in the thread reaches the agent.

## When something fails

- **Run log** on the thread page. Lines prefixed `[unibox]` are unibox's
  and the adapter's standard error. Lines prefixed `[acp]` are the
  worker's errors talking to the agent.
- **Worker log:** wherever `uniworker start` writes.
- **unibox:**
  - `unibox doctor -e personal` checks the env;
  - `unibox task ls` lists the tasks, one for each run at work;
  - `unibox resume uf-<thread>-<run>` opens a run's conversation at a
    terminal.
- **Leftovers:** remove test tasks with `unibox task rm <task>`.

## Afterwards

1. **Publish the kit.**
   - Set `DOCKERHUB_USERNAME` (a variable) and `DOCKERHUB_TOKEN` (a
     secret) in the GitHub repository.
   - Push the tag `kit-v<version>`, which has to match `kit/uniflow-kit.yaml`.
2. **Switch the env to the image.** Point agent-sandboxes' `personal`
   at the published image instead of the directory (its PR #2).
3. **Write down what you learned.** Record what turned out different in
   ADR 0012's consequences, and update this runbook.
