import type { TaskState } from './types'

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

// Task and run states as badges show them.
export const stateVariant: Record<string, string> = {
  QUEUED: 'neutral', RUNNING: 'brand', WAITING_HUMAN: 'warning', DONE: 'success', FAILED: 'danger',
  queued: 'neutral', assigned: 'neutral', running: 'brand', finished: 'success', failed: 'danger', stopped: 'neutral',
}

export const stateLabel = (s: TaskState | string) => s.replace('_', ' ').toLowerCase()

// emoji turns the few Slack shortcodes personas use into characters.
const shortcodes: Record<string, string> = {
  ':hammer_and_wrench:': '🛠️', ':factory:': '🏭', ':bust_in_silhouette:': '👤', ':robot_face:': '🤖',
  ':building_construction:': '🏗️', ':gear:': '⚙️', ':mag:': '🔍',
}
export function emoji(code: string): string {
  return shortcodes[code] ?? (code.startsWith(':') ? '🤖' : code)
}

// money says a cost shortly: $0.28, $12.40; nothing known, a dash.
export function money(amount: number, currency = ''): string {
  if (!amount) return '—'
  const sign = currency === 'USD' || currency === '' ? '$' : ''
  return `${sign}${amount.toFixed(2)}${sign ? '' : ` ${currency}`}`
}
