import { onEvents } from './api'
import type { LiveEvent } from './types'

// One SSE connection for the whole app; pages subscribe to what they show.
type Listener = (e: LiveEvent) => void
const listeners = new Set<Listener>()
let close: (() => void) | null = null

export function subscribe(f: Listener): () => void {
  listeners.add(f)
  close ??= onEvents((e) => listeners.forEach((l) => l(e)))
  return () => {
    listeners.delete(f)
  }
}

// refetching runs load now and again whenever an event passes the filter,
// coalescing bursts of events into one fetch.
export function refetching(load: () => Promise<void>, filter: (e: LiveEvent) => boolean): () => void {
  let timer: ReturnType<typeof setTimeout> | null = null
  void load()
  return subscribe((e) => {
    if (!filter(e) || timer) return
    timer = setTimeout(() => {
      timer = null
      void load()
    }, 150)
  })
}
