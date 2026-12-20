# 0016. Workers say what their agents offer a run

- Status: accepted
- Date: 2026-12-20

## Context

A persona names its agent, model and effort, which the person typed. The
worker asks the agent for the model and effort over ACP, and an agent
that does not offer the value typed runs with its own, which nobody saw:
a model mistyped, or an effort an agent names otherwise (Antigravity's
`thought_level`), was dropped without a word.

What each agent offers is known only in its sandbox: its ACP server lists
the models and efforts in the config options of a session it opens. That
costs no tokens.

## Decision

- A worker opens a session with each agent of an env's sandbox, prompts
  nothing, and reports its models and efforts, and the ones it takes
  when none is chosen, as `Env.Offers`. It asks when the person checks
  the env and after six hours for a running sandbox, alongside the
  sign-ins (ADR 0013), and remembers the answers in `offers.json`.
- The web UI has the person choose a persona's agent from those the
  workers' envs have, and its model and effort from what that agent
  offers, or the agent's own. A persona whose values no worker offers
  says so.
- A run whose agent does not offer the persona's model or effort says so
  in its log, and runs with the agent's own.
- The effort is any of the config options `effort`, `reasoning_effort`
  and `thought_level`.

## Consequences

- An agent's list is as old as its last check: a model an agent added
  shows after the next one.
- Different machines may offer different models to the same agent; the
  web UI offers all of them, and a run on a machine without one says so.
- A persona's values are still free text in the config store; a persona
  written before any check, or for an agent no worker has, keeps working
  as before.
