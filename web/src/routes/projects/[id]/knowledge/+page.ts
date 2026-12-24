import { q, queryClient } from '#lib/queries.ts'

export const load = async () => {
  await queryClient.ensureQueryData(q.knowledge())
}
