// Prefetching what the block editor of a level reads.
import { q, queryClient } from '#lib/queries.ts'

export const loadEditor = (project: number, persona: string) =>
  Promise.all([
    queryClient.ensureQueryData(q.blocks()),
    queryClient.ensureQueryData(q.preview(project, persona)),
    queryClient.ensureQueryData(q.personas()),
    queryClient.ensureQueryData(q.projects()),
  ])
