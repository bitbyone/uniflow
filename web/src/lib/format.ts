import type { TaskState } from './types'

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
