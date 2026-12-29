// An SPA: no server rendering, nothing prerendered; uniflow serves
// index.html for every path.
import { q, queryClient } from '#lib/queries.ts'

export const ssr = false
export const prerender = false

// What the sidebar shows.
export const load = async () => {
  await Promise.all([
    queryClient.prefetchQuery(q.projects()),
    queryClient.prefetchQuery(q.workers()),
    queryClient.prefetchQuery(q.threads()),
    queryClient.prefetchQuery(q.plans()),
  ])
}
