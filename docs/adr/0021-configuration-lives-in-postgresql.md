# 0021. Configuration lives in PostgreSQL, beside the state

- Status: accepted
- Date: 2026-12-21

## Context

ADR 0006 put the configuration (settings, personas, projects, the worker
registry, the tokens handed to the workers) in YAML files in
`~/.config/uniflow`, and the state in PostgreSQL. That split bought
nothing and cost a lot:

- The state refers to the configuration (a task to its project, a run to
  its persona and worker), but no foreign key could say so: a project
  renamed or a persona missing left rows that refer to nothing.
- A change that spans both, such as a plan that makes a project and
  starts a task in it (ADR 0020), was two transactions: a failure between
  them left half of it.
- Two things to back up, migrate and keep consistent, and Slack's tokens
  in a file in the clear.

## Decision

- PostgreSQL holds all of uniflow's configuration and state, in one
  store behind the same ports. The tables are `settings` (one row),
  `personas`, `projects` with `project_repos`, `project_team` and
  `project_flows`, `workers` and `tokens`.
- The state refers to them by foreign keys: `tasks.project_id` and
  `tasks.lead`, `messages.to_persona`, `runs.persona` and `runs.worker_id`
  (set to NULL when a worker is removed). What meant "none" by `''` or `0`
  is NULL: those columns and `questions.run_id`, `task_events.run_id` and
  `plans.task_id`, `run_id` and `question_id`, which refer to their rows.
- A project's default flow refers to one of its flows. A flow is kept as
  the YAML text it is written in (`project_flows.source`), since its
  schema is the flow's (`projects.FlowDef`) and its comments stay.
- Secrets in the database are sealed with AES-GCM by `token.key`, which
  stays in the configuration directory beside `uniflow.yaml`: a dump or a
  backup of the database shows none of them. Slack's tokens are sealed
  too, which they were not in the files.
- The files of an earlier uniflow are imported once, as the database
  migrates: after the tables are made (0008) and before the state is
  made to refer to them (0009), in the same transaction. Projects keep
  their ids. The files are then renamed `*.imported`.
- The machine keeps only what the database cannot: `uniflow.yaml` (where
  to listen, which database) and `token.key`. A worker keeps only its
  server address and credential, and what it found on its own machine.
- `uniflow start --memory` keeps configuration and state in memory.

## Consequences

- Supersedes the configuration part of ADR 0006, and the file in ADR 0013
  that the tokens were kept in.
- One transaction changes configuration and state together, and the
  database refuses a reference to what is not there; the stores map such
  a refusal to `core.ErrInvalid`, a name or channel taken to
  `core.ErrConflict`.
- A persona is still known by its name; renaming one cascades.
- Configuration is no longer edited by hand in files: the web UI, the
  REST API and plans change it.
