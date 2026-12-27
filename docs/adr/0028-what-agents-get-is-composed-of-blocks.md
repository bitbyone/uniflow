# 0028. What agents get is composed of blocks

- Status: accepted, its library and documents whole in the prompt superseded
  by 0030; supersedes the assignments of 0022 and 0024, and the
  extra instructions in a project of 0025
- Date: 2026-12-26

## Context

What a persona starts with came from four kinds of things given in four
ways: its instructions, which were one template per persona; its extra
instructions in a project; and skills, documents and MCP servers, each
assigned to a persona, a project's team or a persona in a project. What is
common to all personas, such as how the company works, had no place: it
was copied into each persona's instructions. Nothing could be reused as a
piece, the order of a prompt was fixed in the code, and a project had to
repeat what could have been said once for every project.

## Decision

- Everything a persona is told or given is a **block**: a *text*, a
  *skill*, a *document*, an *MCP server* (all of its allowed tools or some
  of them) or a *group*, an ordered list of other blocks, groups too.
  `core/blocks` owns them, between `knowledge` and `mcps` and the tasks.
- A block is **defined** in the company, for every project, or in one
  project, which alone may use it. A company block uses only company
  blocks; nothing refers down. A group holds no block twice and never
  itself, not even through another group.
- Blocks are **placed** in ordered lists at four levels: the company's,
  for every persona in every project; a persona's, everywhere; a
  project's, for every persona of its team; and a persona's in one
  project. A persona in a project gets those four, in that order: what
  is common first, what is narrower after. Change a block and every list
  it is placed in has it from the next run: it is inherited, not copied.
- A level may **turn off** a block it inherits, or **replace** it with a
  block of its own of the same kind. That holds for what it gives and for
  the levels after it, and nowhere else.
- A block that a run reaches twice is given once, where it comes first.
  Of two skills of one name, or two blocks of one MCP server, the one
  placed at the narrower level wins, as with the assignments before.
- A block is kept in the **library** to be placed in more places. One that
  is not, and that no list, group or replacement uses, is gone.
- The **prompt** is the blocks in order: a text as it is written, a group
  that says so by its name as a heading, and a document marked *always*
  whole where it is placed. Then uniflow's texts (ADR 0027): the skills,
  the documents to read and the MCP servers, a list each, and the task,
  its conversation, how to work through uniflow, the team, the flow's
  step. A text block is plain text, not a template: nothing in it can
  stop a run.
- A persona keeps its name, description, agent, model and effort; its
  instructions are blocks of its list.
- A change is **one transaction** over blocks, lists and what is turned
  off or replaced, checked as a whole before it is kept.
- The web UI has one editor for all four levels: the blocks of the level
  in place, those it inherits above them, and the prompt they make with
  its tokens beside them.

## Consequences

- A persona's template, its extra instructions in a project and the
  assignments of skills, documents and MCP servers are moved into blocks
  by a migration and are gone. `{{.Persona.DisplayName}}` and
  `{{.Persona.Name}}` in a template become the persona's names; anything
  else a template said is kept as written.
- uniflow's texts no longer step back when a persona's template names the
  task, the conversation or the job token: they are always there. The
  texts for extra instructions and for documents always in the prompt
  are gone.
- The order of the levels is fixed; the order within a level is the
  person's.
- Turning a block off in a project's list turns it off for all its team;
  to turn it off for one persona, it is done in that persona's list in
  the project.
- What an agent itself takes and how tokens are estimated stay as ADR
  0025 says.
