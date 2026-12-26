# 0022. Skills and knowledge are given to personas and teams

- Status: accepted; who is given what, superseded by 0028, documents
  always in the prompt by 0030
- Date: 2026-12-24

## Context

An agent works better with the skills and the documents its work needs,
and worse with those it does not. An env's skills live in its sandbox and
reach every task there, whatever persona works on it. The person keeps
skills and documents in git repositories, writes some just for uniflow,
and wants to say in one place who gets what: a persona everywhere, a
project's team, or a persona in one project.

## Decision

- `core/knowledge` keeps a **registry** of items: skills (a directory with
  a `SKILL.md`) and documents (a markdown file). They come from a
  **source**, a repository with an optional branch and folder, or are
  written in the web UI. A source or an item belongs to every project or
  to one, which alone sees it until the person makes it global.
- **Assignments** give an item, or all of a source, to a persona in every
  project, to a project's whole team, or to a persona in one project. A
  run gets the union; of two that would be in the same place, the one
  given more narrowly.
- **The content is in PostgreSQL**, in the version of a commit. A run gets
  files, not a reference to git: it does not wait for a forge, the worker
  needs no access to the repository, and what a run got stays known
  (`run_knowledge`). A version is kept while it is current or a run got it.
- **Skills wait, documents follow.** A skill tells an agent what to do, so
  a change in its repository is only offered: the person sees the
  difference and takes it. Documents follow their branch on their own.
  Sources are checked every five minutes and on demand. A check that
  fails leaves the content as it was and says why.
- uniflow reads these repositories, and no more, with the git and the git
  login of the machine it runs on, and keeps no token for them. An address
  with a credential in it is refused.
- **Delivery.** The run's spec says that it has files; the worker fetches
  them from `GET /api/runs/{id}/files` with its own credential, as a tar,
  and names their directory in `files` of `unibox.run/v1`, which puts them
  beside the repositories before the agent starts. Skills are where the
  agent looks for its own, `.claude/skills` or `.agents/skills`; documents
  in `uniflow-knowledge/`. HTTP, as a WebSocket message is limited in size.
- The prompt lists the skills and the documents with their paths. A
  document given as *always* is in the prompt itself.
- Agents only read. What they learn goes through their repositories or the
  memory of their persona (ADR 0019).

## Consequences

- Answers what ADR 0011 left open, for knowledge the person provides:
  documents in a repository, kept in the database, read as files.
- A change applies from the next run; a running one keeps what it got.
- The worker needs a unibox that knows `files`. The protocol is extended,
  not broken: an older worker ignores the field, and its agents are then
  told of files they do not have, so both are updated together.
- Files in the task's directory are not in a repository's checkout, so an
  agent does not commit them by accident.
- Skills run what their files say in the sandbox. Who adds a source trusts
  it as they trust the env's own skills.
