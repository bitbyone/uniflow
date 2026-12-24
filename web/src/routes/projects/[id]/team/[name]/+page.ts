import { q, queryClient } from '#lib/queries.ts'

export const load = async ({ params }) => {
  await Promise.all([queryClient.ensureQueryData(q.knowledge()), queryClient.ensureQueryData(q.mcp())])
  return { name: params.name }
}
