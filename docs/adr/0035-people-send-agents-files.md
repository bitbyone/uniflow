# 0035. People send agents files

- Status: accepted
- Date: 2026-12-28

## Context

A message with a file did not reach uniflow at all: Slack marks it as
another kind of message, which was skipped with its text. A screenshot of
what is broken is often the best description there is. Agents already show
the person pictures ([ADR 0034](0034-agents-post-pictures-from-their-sandbox.md)),
over a tool that names a file in the sandbox.

## Decision

- **uniflow takes the files of a message from Slack and keeps them** as
  attachments of it, in the database. A message has any number of them:
  the attachment refers to its message, not the other way round. They are
  of any kind, up to ten of 25 MB with a message.
- **The thread an agent reads names them**, `[attachment 12: page.png, …]`,
  in its prompt, in new messages and in an answer to its question. It gets
  one with **`open_attachment`**: the worker fetches it from the control
  plane and writes it into the run's unibox task, beside the repositories,
  through sbx, and the agent reads it with its own tools. So it works for
  every agent and every kind of file, and the agent may use the file in its
  work. The agents' own pictures are opened the same.
- A run opens what its thread has, and that of the task it was started
  from: a company agent passes a screenshot on by its number. A company
  agent, who reads every task, opens any.
- An iPhone's HEIC photo, which no agent sees, is taken as the JPEG Slack
  makes of it.
- **A file that cannot be taken does not stop its message.** The person is
  told why, alone, and the agent that there was one.
- The web UI shows pictures and lets anything else be saved only: a page
  someone sent would act as uniflow's own.

## Consequences

- uniflow's Slack app needs `files:read`; one installed before asks for a
  reinstall. Until then the text comes through and the person is told.
- What a file says is read by the agent as the rest of the thread is.
  Whoever may write in the channel could tell it the same in words.
- The database grows with the files. Nothing deletes them yet, as nothing
  deletes tasks.
- The web UI does not send files yet; the tasks' side takes them from
  anywhere.
