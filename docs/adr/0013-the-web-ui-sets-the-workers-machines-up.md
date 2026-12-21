# 0013. The web UI hands tokens to the workers and signs their agents in

- Status: accepted; the tokens are kept in PostgreSQL since [0021](0021-configuration-lives-in-postgresql.md)
- Date: 2026-12-19
- Amends: 0008

## Context

ADR 0008 left setting a machine up to the person at that machine, as the
web UI would otherwise send credentials through the control plane. With a
few workers that the person reaches over Tailscale, from a phone as well,
that meant visiting each machine to set a token again when it was
rotated, and to learn what each one lacked. The agents' subscriptions are
signed in from the sandbox, in a terminal that only someone at the
machine could see.

What a machine needs falls in two parts:

- **Tokens**: GitHub's, Copilot's fine-grained token, an API key. unibox
  keeps them in the machine's keychain (`unibox secret set`) and sbx puts
  them into the sandboxes' requests, so none enters a sandbox. A program
  can pipe one in (`unibox secret set --stdin`).
- **Sign-ins**: Claude's and Antigravity's subscriptions, codex's. Each is
  an OAuth flow the agent runs in the sandbox. Away from a browser, each
  prints an address and takes the code the provider's page gives, or a
  device code (`claude auth login`, `agy login --no-browser`, `codex login
  --device-auth`). A sign-in copied between machines would have them
  refresh one token in turn, each spoiling the other's.

## Decision

- **The control plane keeps the tokens and hands them out.** A token is a
  service's, for one env or every env (`fleet.Token`). It is kept in the
  config store, `tokens.yaml`, its value encrypted with AES-GCM by a key of
  its own, `token.key`, made at the first token; both are readable by the
  user alone. The API takes a value and never returns one.
- **Each worker keeps them in its machine's keychain**, through `unibox
  secret set --stdin`, and remembers the version of each it keeps (a
  random id, not a digest of the value) in `tokens.json` beside its runs.
  It reports those versions with its machine; the control plane sends
  what differs (`keep_token`), and has it forget what was removed
  (`drop_token`), when it connects, at each heartbeat and when a token
  changes. A token a worker failed to keep is sent again only when it
  changes or the worker connects again. The machine serves sbx from the
  keychain with no call to the control plane: sbx reads a token once and
  holds it until unibox sets it again.
- **Sign-ins run on the worker for the web UI.** The worker runs the
  agent's own sign-in in the env's sandbox (`sbx exec -it`) in a pseudo
  terminal; what it prints goes to the control plane (`sign_in_output`),
  which shows it without escape sequences, and what the person types goes
  back (`sign_in_input`). The control plane keeps a sign-in in memory
  only, and nothing typed into it. Copilot signs in with its token, so a
  sandbox recreated keeps it.
- **The worker says whether each agent is signed in**, which it learns
  in the sandbox and so starts it: for a running sandbox every 30
  minutes, for any when the person asks (`check_sign_ins`), after a
  sign-in, and after a run of the env fails, so that a sign-in that ran
  out shows where it broke something. It keeps the answers in
  `sign-ins.json`, each with when it was checked.
- **The control plane says what each worker lacks** (`fleet.Gap`): a
  problem on the machine, an env without its sandbox, a token an env
  needs that is kept nowhere or failed to be kept, an agent not signed in
  or not checked yet. The web UI lists them on each worker with what
  fixes them.

## Consequences

- unibox, its envs and their sandboxes are still made on the machine: an
  env's first sandbox asks there to approve its bindings.
- The control plane holds every token handed out. The web UI has no login
  yet and is reached over Tailscale alone: anyone on the tailnet can
  replace a token or sign a worker in to their own account, though none
  can read a token back. Authentication of the web UI matters more now.
- `token.key` beside `tokens.yaml` keeps a backup or a pasted file from
  showing a token, not someone with the user's account on the machine.
- A token the person keeps on a machine by hand, such as `gh auth token`,
  is replaced when the control plane hands out one of the same service
  and scope. Removing it in the web UI removes it from the machine too.
- An agent's sign-in that is kept in the sandbox (Antigravity's) is lost
  when the sandbox is made anew, and has to be signed in again.
- The protocol grows by these messages; `protocol.Version` stays, as a
  worker that does not know them only logs them.
