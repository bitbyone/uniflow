# 0030. Texts mention documents, and uniflow checks each agent has them

- Status: accepted; supersedes the documents put whole in a prompt of 0022
  and 0028, and the library of 0028
- Date: 2026-12-26

## Context

Blocks ([ADR 0028](0028-what-agents-get-is-composed-of-blocks.md)) were
made in two places: texts and groups in a library, skills, documents and
MCP servers under Knowledge. A document could be read when needed or put
whole in the prompt, which made it a text by another name. An instruction
had no way to say *read this before you do that*: it could only hope that
the agent finds a document by its description. A repository's folder of
documents was a list of files in the prompt, laid out anew on the agent's
disk, so links between them broke. And when a text or a document led to
something the agent had not been given, no one was told.

## Decision

- All blocks are made on one page, **Blocks**: the company's under
  Company, for every project, and a project's own in the project, which
  sees the company's beside them and may turn them off for its team.
  Lists only place them.
- What an agent has to know always is **instructions** (a text). A
  **document** is always read when needed: the prompt says where it is and
  what it is about.
- A **folder** of documents from git is one block. It has a name and says
  when to read it, takes one line of the prompt, and keeps its place in
  its repository on the agent's disk. Links between documents of one
  repository hold, those of two of its folders too.
- Instructions, and documents written in uniflow, **mention** a skill, a
  document or a folder: `@api-docs`, `@api-docs/login.md`. A run gets where
  it is instead. A mention stays plain text, so that texts can come from
  git one day. When the thing is renamed, uniflow renames it in the texts.
  An `@` that names nothing there is stays as it is written.
- Neither a mention nor a link **gives** anything. For every persona in
  every project uniflow says which of them lead to what it does not get,
  and offers to add it: to the group the text is in, for all who have
  that, or only there. A run starts all the same; the mention then says
  that the thing is not available.
- A project's text sees its project's things before the company's; a
  company's text sees only the company's.
- A project's block may be made the company's, with all of the project it
  holds, gives or mentions.
- Before a folder is added, uniflow shows the repository's folders and the
  links that lead out of each.

## Consequences

- What a document links to is kept with each of its versions, so the check
  reads no files. Only links to markdown files count: images and code are
  not copied, and a link to them leads nowhere for the agent.
- Documents read before are read once more, for their links.
- A document that was put whole in a prompt is read when needed now.
- A repository read at two branches is in two directories, named by
  number: a link does not cross from one to the other.
- A mention of a thing that is deleted stays as plain text. The page says
  which texts name it before it is removed.
