# 0025. A person sees all a persona is given, and what it takes

- Status: accepted; who is given what, superseded by 0028
- Date: 2026-12-24

## Context

What an agent starts with comes from many places: the persona's
instructions, uniflow's own words, skills, documents and MCP servers, each
given to the persona, the team, or the persona in the project (ADR 0022,
0023, 0024). No page says what comes out of it, why something given does
not get there, or how much of the context window is gone before the work
starts. And a persona's instructions are the same everywhere: to tell it
one more thing in one project takes a copy of it.

## Decision

- What a run is given is put together in **one place**, which dispatch and
  a preview both use. The preview puts placeholders where the task, its
  conversation and the job token go.
- The prompt is a list of **parts**, each with what it is. What was given
  but does not get in, as something narrower counts or a server is not
  signed in, is said with the reason.
- A persona has **extra instructions in a project**, after its own. They
  are kept as they are written and are not a template: nothing in them can
  stop a run.
- **Tokens are estimated** from length, four bytes to a token, for every
  model alike. A skill counts by its name and description and a document
  by its line in the prompt, as that is what the agent starts with; what
  reading one adds is said beside it.
- What the **agent itself** takes is measured, not guessed: the worker
  keeps the first size of the context the agent reports in a run, the
  server how much it gave that run. The difference, from the latest run of
  the same agent and model, is the agent's own. Until there is one, the
  page says that it is not known.
- The web UI shows it as a map of a persona in a project: where each thing
  comes from, what it is, who gets it. Things are given, changed and taken
  away there. It lays itself out; places of nodes are not kept.

## Consequences

- `runs` keeps the tokens given with each run, and the project owns the
  extra instructions.
- The estimates are off by some tens of percent for code or languages
  other than English; they are shown as such.
- The tools of MCP servers are an upper bound, as some agents load them
  only when they need them. An agent that finds the skills itself lists
  them a second time, which the measured share then holds.
- An agent that first reports its context late in a turn makes its own
  share look bigger than it is.
