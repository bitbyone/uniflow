// Prefetching what the block editor of a level reads, and the page of all
// blocks.
import { q, queryClient } from '#lib/queries.ts'

const common = () => [
  queryClient.ensureQueryData(q.blocks()),
  queryClient.ensureQueryData(q.personas()),
  queryClient.ensureQueryData(q.projects()),
  queryClient.ensureQueryData(q.knowledge()),
  queryClient.ensureQueryData(q.mcp()),
]

export const loadBlocks = () => Promise.all(common())
export const loadEditor = (project: number, persona: string) => Promise.all([...common(), queryClient.ensureQueryData(q.preview(project, persona))])
