import { q, queryClient } from '#lib/queries.ts'

export const load = async () => {
  await Promise.all([queryClient.ensureQueryData(q.workers()), queryClient.ensureQueryData(q.tokens())])
}
