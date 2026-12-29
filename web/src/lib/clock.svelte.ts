// Time that goes on by itself: whatever reads now() is drawn anew each
// second, for as long as it is on screen.
import { createSubscriber } from 'svelte/reactivity'

const tick = createSubscriber((update) => {
  const t = setInterval(update, 1000)
  return () => clearInterval(t)
})

export function now(): number {
  tick()
  return Date.now()
}

// since is how many seconds ago it was; the server's clock may be ahead.
export const since = (at: string | number) => Math.max(0, Math.floor((now() - new Date(at).getTime()) / 1000))

// clock says seconds as one reads a wait: 0:05, 12:40, 3 h, 2 d.
export function clock(s: number): string {
  if (s < 3600) return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`
  return s < 86_400 ? `${Math.floor(s / 3600)} h` : `${Math.floor(s / 86_400)} d`
}
