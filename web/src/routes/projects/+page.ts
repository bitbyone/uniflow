import { q, queryClient } from '#lib/queries.ts'

export const load = async () => {
  await Promise.all([
    queryClient.ensureQueryData(q.projects()),
    queryClient.ensureQueryData(q.personas()),
    queryClient.ensureQueryData(q.workers()),
    queryClient.ensureQueryData(q.tasks()),
  ])
}
