// What an agent at work does now, in words, and how far its start is.
import type { AtWork, Persona, Project } from './types'

const and = (names: string[]) => (names.length > 1 ? `${names.slice(0, -1).join(', ')} and ${names.at(-1)}` : (names[0] ?? ''))
const or = (names: string[]) => names.join(' or ')

// repoNames are a project's repositories as one calls them.
const repoNames = (p?: Project) => (p?.repos ?? []).map((r) => r.url.replace(/\.git$/, '').split('/').at(-1) ?? r.url)

// held says it waits for something other than its own work.
export const held = (w: AtWork) => w.lost || !!w.waits

export function doing(w: AtWork, project: Project | undefined, personas: Persona[]): string {
  if (w.lost) return `${w.worker_id} is out of reach. The agent may still be at work there.`
  if (w.waits) {
    const { workers, askers } = w.waits
    const names = askers.map((a) => personas.find((p) => p.name === a)?.display_name ?? a)
    switch (w.waits.for) {
      case 'slot':
        return `Waits for a free slot on ${or(workers)}.${names.length ? ` ${and(names)} ${names.length > 1 ? 'hold theirs' : 'holds one'} until you answer.` : ''}`
      case 'worker':
        return `Waits for ${or(workers)}, which is offline.`
      case 'setup':
        return `Waits for a worker with env ${w.env} and ${w.agent}. There is none.`
    }
  }
  if (w.state === 'queued') return 'About to start'
  if (w.state === 'assigned') return `Preparing on ${w.worker_id}`
  const repos = repoNames(project)
  switch (w.step) {
    case 'sandbox':
      return `Starting the sandbox on ${w.worker_id}`
    case 'code':
      return repos.length ? `Cloning ${and(repos)}` : 'Preparing its directory'
    case 'agent':
      return `Starting ${w.agent}`
  }
  return w.text || 'Working'
}

// steps are those of its start with the one it is at, none once it works or
// while it waits.
export function steps(w: AtWork, project: Project | undefined): { names: string[]; at: number } | null {
  if (held(w) || (w.state === 'running' && (!w.step || w.step === 'work'))) return null
  const all = [['queued', 'Queue'], ['sandbox', 'Sandbox'], ...(project?.repos?.length ? [['code', 'Code']] : []), ['agent', 'Agent'], ['work', 'Work']]
  const on = w.state === 'queued' ? 'queued' : w.step || 'sandbox'
  return { names: all.map(([, name]) => name), at: Math.max(all.findIndex(([s]) => s === on), on === 'code' ? 1 : 0) }
}
