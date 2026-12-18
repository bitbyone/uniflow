import { q, queryClient } from '#lib/queries.ts'

export const load = async () => {
  await Promise.all([queryClient.ensureQueryData(q.tasks()), queryClient.ensureQueryData(q.projects())])
}
