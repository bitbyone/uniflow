import { q, queryClient } from '#lib/queries.ts'

export const load = async ({ params }) => {
  const id = Number(params.id)
  await queryClient.ensureQueryData(q.thread(id))
  return { id }
}
