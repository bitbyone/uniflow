// Prefetching what the cards of the projects or of the rooms say.
import { q, queryClient } from '#lib/queries.ts'

export async function loadCards(room: boolean) {
  const [projects] = await Promise.all([
    queryClient.ensureQueryData(q.projects()),
    queryClient.ensureQueryData(q.personas()),
    queryClient.ensureQueryData(q.workers()),
  ])
  await Promise.all(projects.filter((p) => p.room === room).map((p) => queryClient.prefetchQuery(q.projectOverview(p.id))))
}
