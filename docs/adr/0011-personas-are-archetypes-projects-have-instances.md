# 0011. Personas are archetypes; each project has its own instances

- Status: accepted in part by 0017 and, for the knowledge base, by 0022
- Date: 2026-12-18

## Context

Personas (the reviewer, the engineer…) are global today, and a project
names one. With several agents per thread ([ADR 0010](0010-agents-collaborate-in-a-thread.md)),
a project needs a team of personas. The same reviewer should start the
same everywhere, but a project may need it to work differently. Work on a
project also produces knowledge that its agents should be able to use.

## Decision

- A global persona is an **archetype**: its description, prompt, agent,
  model and effort.
- The person assigns archetypes to a project in the web UI. The project
  then has an **instance** of each. The instance stores only the fields
  the project changed. Every other field follows the archetype, so a
  change to the archetype reaches each project that did not override it.
  The web UI shows what is overridden and can reset it to the archetype.
- Only the person edits personas, archetypes and instances alike. Agents
  never change a persona's description.
- A project has a **knowledge base**: material that comes out of work on
  the project, which its agents can read and add to. It belongs to the
  project, not to a persona.

## Consequences

- Projects name their personas by the archetype's name. The project's
  settings from ADR 0010 (orchestrator, default lead, who may take part)
  pick from its instances.
- Renaming or removing an archetype affects every project that has it.
  The web UI says which projects those are first.
- Open: where the knowledge base lives (files in a repository, the
  database, or a tool behind MCP), and how agents read and write it.
