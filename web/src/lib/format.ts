export function ago(iso: string | null | undefined): string {
  if (!iso) return ''
  const s = Math.max(0, (Date.now() - new Date(iso).getTime()) / 1000)
  if (s < 60) return `${Math.floor(s)}s ago`
  if (s < 3600) return `${Math.floor(s / 60)}m ago`
  if (s < 86400) return `${Math.floor(s / 3600)}h ago`
  return new Date(iso).toLocaleDateString()
}

export function bytes(n: number): string {
  if (!n) return '0'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.min(units.length - 1, Math.floor(Math.log(n) / Math.log(1024)))
  return `${(n / 1024 ** i).toFixed(i ? 1 : 0)} ${units[i]}`
}

export function pct(used: number, total: number): number {
  return total ? Math.round((used / total) * 100) : 0
}

// emoji turns the few Slack shortcodes personas use into characters.
const shortcodes: Record<string, string> = {
  ':hammer_and_wrench:': '🛠️', ':factory:': '🏭', ':bust_in_silhouette:': '👤', ':robot_face:': '🤖',
  ':building_construction:': '🏗️', ':gear:': '⚙️', ':mag:': '🔍',
}
export function emoji(code: string): string {
  return shortcodes[code] ?? (code.startsWith(':') ? '🤖' : code)
}
