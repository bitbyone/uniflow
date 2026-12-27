# 0033. Personas may have Slack apps of their own

- Status: accepted, after a trial with one persona on the free plan
- Date: 2026-12-27

## Context

Personas post through uniflow's one Slack app, under their name and
picture. Slack does not know them: it offers none of them after an `@`,
and it has to load their pictures from an address the internet reaches
([ADR 0031](0031-personas-have-pictures-the-person-uploads.md)). Slack's
own answer is an app for each, which the person did not want to make and
install by hand.

An app may now make others, a *manager app* in Slack's words: it creates
an app from a manifest, uploads its icon, and installs it, with a token of
the person's. Slack asks for no review while it serves its own workspace.

## Decision

- **uniflow's app is a manager app.** The person adds three user scopes
  to it and gives uniflow the user token, once.
- **A persona is given an app, one by one.** uniflow makes it, sets its
  picture, installs it and invites it into the persona's channels. What was
  done is kept after each step, so that a second try makes no second app.
  A persona's new name or face goes to its app.
- **uniflow's app still hears for all.** The personas' apps subscribe to
  no messages; a mention of one is turned into the persona's name, and the
  rest is as before (ADR 0029, ADR 0017). Each has a Socket Mode
  connection, as Slack sends a click to the app that posted the button.
- **A persona with an app posts as itself.** What Slack refuses it,
  uniflow's app posts in its place, as for a persona without one.
- The apps are in the database with their tokens sealed, and a foreign key
  to the persona.

## Consequences

- `@Boss` is offered by Slack, everywhere it is in the channel, with its
  picture and without an address on the internet.
- The user token can make and install apps in the person's name: it is the
  strongest secret uniflow has.
- The free plan allows ten apps. Whether apps made by another count is not
  documented, and one app did not show it; Slack's refusal is shown to
  the person, and the persona keeps posting through uniflow's app.
- Once all personas have one, the public address of ADR 0031 can go.
