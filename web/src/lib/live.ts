// Live events from the control plane invalidate what they name; TanStack
// Query refetches what is on screen.
import { onEvents } from './api'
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
    case 'task.updated':
    case 'message.created':
    case 'message.updated':
    case 'question.updated':
    case 'run.updated':
      void exact(keys.tasks)
      if (e.task_id) void exact(keys.task(e.task_id))
      // Each project's tasks and overview: an event names a task, not its
      // project.
      void queryClient.invalidateQueries({ queryKey: keys.projects, predicate: (q) => q.queryKey.length === 3 })
      break
    case 'task.event':
      if (e.task_id) void exact(keys.taskEvents(e.task_id))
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
  return onEvents(invalidate, () => void queryClient.invalidateQueries())
}
