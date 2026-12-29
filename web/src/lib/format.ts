import type { ThreadState } from './types'

// tokens says a count of tokens shortly: 950, 25k, 1.2M.
export function tokens(n: number): string {
  if (n < 1000) return String(n)
  if (n < 1_000_000) return `${Math.round(n / 1000)}k`
  return `${(n / 1_000_000).toFixed(1)}M`
}

// about says an estimate of tokens, finer where that says something.
export function about(n: number): string {
  return `≈ ${n >= 1000 && n < 10_000 ? `${(n / 1000).toFixed(1)}k` : tokens(n)}`
}

export function pct(used: number, total: number): number {
  return total ? Math.round((used / total) * 100) : 0
}

// What a state says, whatever has it: a thread, a run, a plan, a machine.
// Its colours are the tokens --uf-<tone>-*.
export type Tone = 'done' | 'failed' | 'active' | 'waiting' | 'idle'

const states: Record<string, [Tone, string]> = {
  QUEUED: ['idle', 'Queued'], RUNNING: ['active', 'Working'], WAITING_HUMAN: ['waiting', 'Needs you'], DONE: ['done', 'Done'], FAILED: ['failed', 'Failed'],
  queued: ['idle', 'Queued'], assigned: ['idle', 'Assigned'], running: ['active', 'Working'], finished: ['done', 'Finished'], failed: ['failed', 'Failed'], stopped: ['idle', 'Stopped'],
  proposed: ['waiting', 'Proposed'], applied: ['done', 'Applied'], rejected: ['idle', 'Rejected'],
  online: ['done', 'Online'], offline: ['idle', 'Offline'],
}

export const stateTone = (s: ThreadState | string): Tone => states[s]?.[0] ?? 'idle'
export const stateLabel = (s: ThreadState | string) => states[s]?.[1] ?? s.replaceAll('_', ' ').toLowerCase()

// emoji turns the few Slack shortcodes personas use into characters.
const shortcodes: Record<string, string> = {
  ':hammer_and_wrench:': '🛠️', ':factory:': '🏭', ':bust_in_silhouette:': '👤', ':robot_face:': '🤖',
  ':building_construction:': '🏗️', ':gear:': '⚙️', ':mag:': '🔍',
}
export function emoji(code: string): string {
  return shortcodes[code] ?? (code.startsWith(':') ? '🤖' : code)
}

// The pictures a persona may have, each in static/faces, with a simpler
// one for where it is small.
export const faces = ['architect', 'engineer', 'reviewer', 'tester', 'chief', 'product', 'robot']

// ownFace says whether a face is one the person uploaded, named by its hash.
export const ownFace = (face: string) => /^[0-9a-f]{64}$/.test(face)
export const faceURL = (face: string, small = false) => (ownFace(face) ? `/avatars/${face}.png` : `/faces/${face}${small ? '-small' : ''}.svg`)

// money says a cost shortly: $0.28, $12.40; nothing known, a dash.
export function money(amount: number, currency = ''): string {
  if (!amount) return '—'
  const sign = currency === 'USD' || currency === '' ? '$' : ''
  return `${sign}${amount.toFixed(2)}${sign ? '' : ` ${currency}`}`
}
