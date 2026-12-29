import { q, queryClient } from '#lib/queries.ts'

export const load = async ({ parent }) => {
  const { id } = await parent()
  await queryClient.ensureQueryData(q.projectThreads(id))
}
