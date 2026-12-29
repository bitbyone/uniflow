import { q, queryClient } from '#lib/queries.ts'

export const load = async ({ parent }) => {
  const { id } = await parent()
  await Promise.all([queryClient.ensureQueryData(q.projectThreads(id)), queryClient.ensureQueryData(q.projectOverview(id))])
}
