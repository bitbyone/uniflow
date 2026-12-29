# 0037. The web UI says what goes on and what is waited for

- Status: accepted
- Date: 2026-12-29

## Context

uniflow waits for much outside of it: sandboxes, clones, agents, workers,
people. The web UI said *Working* from the moment unibox was launched,
though an agent first did something 7 to 33 seconds later; it still said so
when the worker had dropped out. A queued agent gave no reason, and a page
that had lost its connection looked like one where nothing happens. What
waits for the person was spread over projects.

## Decision

- **An overview is the first page**: all that waits for the person, every
  agent at work or about to be, and what ended last, in every project and
  room. A question is answered there by its buttons; a plan is only opened
  from there, as one decides on it with its changes in sight. `runs` puts
  it together (`GET /api/overview`), being the slice that sees threads,
  workers and runs.
- **The worker tells the steps of a start** with `run_step`: the sandbox,
  the code, the agent, work. It tells only what it sees: unibox saying it
  prepares the task, the agent answering over ACP. They are kept with the
  run, in PostgreSQL, so that earlier starts say how long a step usually
  takes, and one that takes longer says so. A start never goes back, as
  reports may overtake each other.
- **A queued run says why**: every worker that could take it is full, and
  which agent holds a slot while it waits for an answer; those that could
  are offline; or there is none.
- **A run whose worker is offline is out of reach**, not at work. The
  server pings the workers, and drops one that does not answer in time: a
  machine without power or network never says it is gone.
- **A lost connection is said on every page**, with how old what one sees
  is.
- **One line for whatever goes on**, the component `Doing`, everywhere.

## Consequences

- An older worker tells no steps; its runs are at work once they start, as
  before. The protocol is only extended.
- A run stays active while its worker is away, and is settled when it
  comes back, as before; only what is said of it changed.
- The checks a machine does for itself, Slack, and other services are not
  on the overview yet. They will use the same line.
