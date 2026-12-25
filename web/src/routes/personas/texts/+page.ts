import { q, queryClient } from '#lib/queries.ts'

export const load = () => queryClient.ensureQueryData(q.texts())
