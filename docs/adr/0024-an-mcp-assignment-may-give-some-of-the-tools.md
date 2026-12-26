# 0024. An MCP assignment may give some of the tools

- Status: accepted; who is given what, superseded by 0028
- Date: 2026-12-24

## Context

ADR 0023 allows tools per server, so whoever is given a server has all of
them. A lead that only reads the tracker and an engineer that writes to
it then need the same server twice, with two sign-ins.

## Decision

- What the person allows on the server stays the limit, and the place
  where new and changed tools wait.
- An **assignment** gives all the allowed tools, those allowed later too,
  or only those chosen for it. Chosen tools that are gone or no longer
  allowed are not given; they never turn into all.
- Of a server given to a persona more than once, the assignment **given
  most narrowly** says the tools: the persona in the project, then the
  project's team, then the persona everywhere. Not their union: a narrower
  one must be able to take tools away.
- uniflow refuses a call to a tool the run was not given, as it does one
  not allowed. A run's tools are fixed when it is dispatched.
- Chosen tools refer to the server's by foreign keys, so a look at a
  server updates its tools in place.

## Consequences

- Extends ADR 0023; one server and one sign-in serve personas with
  different rights.
- A team's assignment also narrows a persona that has more everywhere;
  the project's page says so.
- A tool a server drops and brings back is chosen, as it is allowed, again.
