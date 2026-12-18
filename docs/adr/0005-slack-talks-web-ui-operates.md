# 0005. Slack is where people talk to agents; the web UI is for operating uniflow

- Status: accepted
- Date: 2026-12-18

## Context

Conversation with agents happens on the go in Slack. Monitoring,
debugging and tuning (personas, prompts, parameters, and later graphs)
need a proper UI, and local development must work without a Slack workspace.

## Decision

- A project is a Slack channel. A top-level message starts a task, and the
  thread is its conversation.
- Threads (messages, questions, buttons) are stored in PostgreSQL. Slack
  mirrors them, and Slack replies and clicks come back as the same calls the web UI makes.
- The web UI monitors, configures and debugs. It can start a task and post
  into a thread as a debugging aid, which also makes it possible to run locally without Slack.
- Without Slack tokens, the Slack adapter is off and nothing else changes.

## Consequences

- Slack specifics (persona username and icon, the status message edited in
  place, file uploads) stay in `internal/server/slack`.
