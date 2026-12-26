# 0020. Agents plan uniflow's configuration; the person applies it

- Status: accepted; the control project, superseded by [0029](0029-company-agents-work-in-rooms.md)
- Date: 2026-12-20

## Context

The person wants to ask in Slack, in a channel such as #all-hands, for
uniflow to be set up: "make me a project X", with its Slack channel, its
repositories and its team. Agents could not touch uniflow's
configuration: their job token reaches their task's tools alone (rule
5), and Slack messages outside a project's channel went nowhere.

Letting an agent change the configuration would let anything that
misleads it do so. unibox has the same problem with `unibox do`, and
solves it with plans: a declarative spec an agent writes, checked
against what there is, shown to the person, and carried out only when
they start it.

## Decision

- **A plan** (`uniflow.plan/v1`): a summary, concerns, and steps, each the
  state one object is to be in:
  - `uniflow.slack-channel/v1`: a channel, made unless it is there, with
    people invited by the names Slack shows them by;
  - `uniflow.project/v1`: a project, made if none has its name, else
    changed in the fields the step gives; its channel by ID, or `#name`
    for one the plan makes or there is;
  - `uniflow.task/v1`: a task started in a project.
  More kinds (personas, flows, workers) come as they are needed.
- **The `plans` slice** checks a plan against uniflow as it is, saying
  what each step would add, change or do and what does not hold; keeps a
  plan proposed; applies it step by step, a failed step ending it; and
  exports uniflow as a plan. It sits between `tasks` and `runs`.
- **A control project** (`Project.Operator`): its agents get three more
  tools, over the worker's MCP server as all their tools: `uniflow_state`,
  `check_plan` and `propose_plan`, and a prompt that says how to plan.
  The control plane refuses them to any other project's agents.
  `propose_plan` asks the person, in the task's thread, with the plan's
  changes and the answers *Apply* and *Reject*; the tool waits, and says
  what applying did. Words instead of a button reject the plan and go
  back to the agent.
- **The control plane applies a plan**, never an agent, once the person
  takes it: in the thread, in the web UI's Plans, or at a terminal
  (`uniflow validate|apply --spec`), all over the REST API
  (`/api/state`, `/api/plans`, `…/check`, `…/apply`, `…/reject`).
- Every plan is kept (`plans`), with who proposed and decided it and
  what each step did; a plan of a task is also an event of it.
- The Slack app gets `channels:read`, `groups:read`, `channels:manage`
  and `groups:write`, to find and make channels and invite people.

## Consequences

- The person can ask for uniflow to be set up from Slack, and sees every
  change before it is made.
- An installed Slack app needs reinstalling for the new scopes.
- A plan is not one transaction: a step that fails leaves the steps
  before it done, which the plan's results say.
- The REST API, and so the CLI, has no login yet, as the web UI has
  none: anyone on the tailnet can apply a plan.
