import { q, queryClient } from '#lib/queries.ts'

export const load = async ({ params }) => {
  const id = Number(params.id)
  await queryClient.ensureQueryData(q.plan(id))
  return { id }
}
