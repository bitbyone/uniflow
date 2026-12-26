import { q, queryClient } from '#lib/queries.ts'

export const load = () => Promise.all([queryClient.ensureQueryData(q.blocks()), queryClient.ensureQueryData(q.personas()), queryClient.ensureQueryData(q.projects())])
