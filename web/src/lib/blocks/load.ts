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

export async function loadBlocks() {
  await Promise.all(common())
}
export async function loadEditor(project: number, persona: string) {
  await Promise.all([...common(), queryClient.ensureQueryData(q.preview(project, persona))])
}
