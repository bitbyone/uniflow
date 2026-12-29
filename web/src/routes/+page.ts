import { q, queryClient } from '#lib/queries.ts'

export const load = async () => {
  await Promise.all([q.now(), q.plans(), q.workers(), q.personas(), q.projects()].map((o) => queryClient.ensureQueryData(o as ReturnType<typeof q.now>)))
}
