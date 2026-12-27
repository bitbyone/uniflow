import { error } from '@sveltejs/kit'
import { q, queryClient } from '#lib/queries.ts'

export const load = async ({ params }) => {
  const id = Number(params.id)
  if (!Number.isInteger(id) || id <= 0) error(404, 'No such project')
  const [projects] = await Promise.all([queryClient.ensureQueryData(q.projects()), queryClient.ensureQueryData(q.personas()), queryClient.ensureQueryData(q.workers())])
  return { id, room: !!projects.find((p) => p.id === id)?.room }
}
