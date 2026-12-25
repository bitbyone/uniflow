# 0027. What uniflow tells agents is the person's to change

- Status: accepted
- Date: 2026-12-25

## Context

A person sees all a persona is given (ADR 0025), but a good part of it was
written in uniflow's code: how to work through its tools, what a team or a
flow's step means, how to plan its configuration. Some was not shown at
all: what an agent hears when a message comes, and how its tools are
described. Words that steer an agent, and that the person can neither find
nor change, make it do things nobody asked for.

## Decision

- Everything uniflow itself says to an agent in its prompt, and when
  messages wait for it, is a **text**: a Go template with a name, when it
  is said, and the fields it can use. `config` owns them, and runs say
  nothing in words of their own.
- uniflow brings each text. PostgreSQL holds **only those the person
  changed**, so the others follow uniflow's version, and one taken back is
  uniflow's again. A text left empty adds nothing, if agents can do
  without it.
- A change is **tried before it is kept**, with every kind of value its
  fields can have. One that does not render, or leaves out what an agent
  cannot work without, such as the job token, is refused.
- Each part of a prompt names the text it was made with. The web UI lists
  the texts under Personas and leads there from each part.
- The server sends the worker the words of a new message with it.
- How **tools** are described is part of the protocol. The worker serves
  it to agents and the web UI shows the same, to be read only: the
  descriptions and the arguments belong to the code that takes the call.
- What a persona is to do, such as opening a pull request, is the
  persona's to say. The common text no longer does.

## Consequences

- Two things are still only in the code: the tools' descriptions, which
  are shown, and what a tool answers or refuses, which is kept with the
  task's events.
- A text the person changed does not get what a later uniflow says better.
  The page marks it as changed.
- The agent's own system prompt, and the `CLAUDE.md` or `AGENTS.md` of the
  repositories, are not uniflow's and are not shown. unibox adds to the
  latter only for envs that have instructions set, or tasks with more
  repositories.
