// Live events from the control plane invalidate what they name; TanStack
// Query refetches what is on screen.
import { onEvents } from './api'
import { connection } from './connection.svelte.ts'
import { keys, queryClient } from './queries'
import type { LiveEvent } from './types'

function invalidate(e: LiveEvent) {
  const exact = (queryKey: readonly unknown[]) => queryClient.invalidateQueries({ queryKey, exact: true })
  // What a persona is given is put together from all of these, and a run
  // measures it.
  if (['knowledge.updated', 'mcp.updated', 'config.updated', 'run.updated'].includes(e.kind)) {
    void queryClient.invalidateQueries({ queryKey: keys.blocks })
  }
  switch (e.kind) {
    case 'thread.updated':
    case 'message.created':
    case 'message.updated':
    case 'question.updated':
    case 'run.updated':
      void exact(keys.now)
      void exact(keys.threads)
      if (e.thread_id) void exact(keys.thread(e.thread_id))
      // Each project's threads and overview: an event names a thread, not its
      // project.
      void queryClient.invalidateQueries({ queryKey: keys.projects, predicate: (q) => q.queryKey.length === 3 })
      break
    case 'thread.event':
      if (e.thread_id) void exact(keys.threadEvents(e.thread_id))
      break
    case 'plan.updated':
      void queryClient.invalidateQueries({ queryKey: keys.plans })
      void exact(keys.projects)
      void exact(keys.channels)
      break
    case 'knowledge.updated':
      void queryClient.invalidateQueries({ queryKey: keys.knowledge })
      break
    case 'mcp.updated':
      void exact(keys.mcp)
      break
    case 'run.log':
      if (e.id) void exact(keys.logs(e.id))
      break
    case 'worker.updated':
      void exact(keys.now)
      void exact(keys.workers)
      void exact(keys.tokens)
      break
    case 'config.updated':
      void exact(keys.tokens)
      void exact(keys.workers)
      void exact(keys.projects)
      void exact(keys.personas)
      void exact(keys.faces)
      void exact(keys.slackApps)
      void exact(keys.texts)
      void exact(keys.settings)
      void exact(keys.channels)
      break
  }
}

// connectLive listens until the returned function is called; the browser
// reconnects on its own.
export function connectLive(): () => void {
  return onEvents(invalidate, () => void queryClient.invalidateQueries(), (at) => (connection.lost = at))
}
