# 0014. Questions offer choices with what each means

- Status: accepted
- Date: 2026-12-19

## Context

`ask_human` took options as labels, shown as buttons in Slack and the web
UI. A decision the person has to weigh, such as which design to take,
needs more than a label: what each answer means, what it costs. Agents
put that in the question's text, away from the buttons, or left it out.

Slack's radio buttons take a description of 75 characters, and in a
message they answer at the first tap, with no button to confirm.

## Decision

- `ask_human` takes `choices` beside `options`: each a label and a
  detail of a few lines. Both stay; the protocol only grows.
- A question keeps its answers as `tasks.Option` (label, detail), stored
  in the same `options` column; an option kept as a label alone, as
  before, still reads.
- When any answer has a detail, Slack lists the answers under the
  question, each its label in bold and its detail on the same line, above
  one row of buttons with their labels; a card for each, with a divider
  and a button of its own, was long on a phone. The web UI, with room to
  spare, shows a card for each with its button. Answers without a detail
  stay a row of buttons.
- The answer is the label, as before.

## Consequences

- A list of answers is longer in the thread than a row of buttons; the
  persona's instructions ask for choices only when the answers need
  weighing.
- A detail is one line in Slack: its line breaks become spaces.
- An agent's Markdown is turned into Slack's mrkdwn for bold and links
  only.
- The web API gives a question's options as objects, not strings.
