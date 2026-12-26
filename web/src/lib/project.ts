// What a project's space says of it: whether its env can take runs now,
// and who is on its team.
import type { Persona, Project, Worker } from '#lib/types.ts'

export interface EnvStatus {
  // Workers whose machine has the env with uniflow's kit.
  workers: string[]
  online: string[]
  ok: boolean
  text: string
}

export function envStatus(workers: Worker[], env: string): EnvStatus {
  const has = workers.filter((w) => w.approved && (w.status?.machine?.envs ?? []).some((e) => e.name === env && e.kit))
  const online = has.filter((w) => w.status?.online).map((w) => w.id)
  const text = !has.length ? 'on no worker' : online.length ? `on ${online.join(', ')}` : `${has.map((w) => w.id).join(', ')}, offline`
  return { workers: has.map((w) => w.id), online, ok: online.length > 0, text }
}

// envNames are the envs runs can go to: those the workers' machines have
// with uniflow's kit.
export function envNames(workers: Worker[]): string[] {
  return [...new Set(workers.filter((w) => w.approved).flatMap((w) => (w.status?.machine?.envs ?? []).filter((e) => e.kit).map((e) => e.name)))].sort()
}

// notSignedIn says of each agent of an env signed in on no worker that has
// it why: not signed in, or not checked yet.
export function notSignedIn(workers: Worker[], env: string): Map<string, string> {
  const out = new Map<string, { out: string[]; unchecked: string[] }>()
  const signedIn = new Set<string>()
  for (const w of workers) {
    if (!w.approved) continue
    for (const e of w.status?.machine?.envs ?? []) {
      if (e.name !== env || !e.kit) continue
      for (const s of e.sign_ins ?? []) {
        if (s.state === 'signed_in') {
          signedIn.add(s.agent)
          continue
        }
        const got = out.get(s.agent) ?? { out: [], unchecked: [] }
        ;(s.state === 'signed_out' ? got.out : got.unchecked).push(w.id)
        out.set(s.agent, got)
      }
    }
  }
  return new Map(
    [...out].filter(([a]) => !signedIn.has(a)).map(([a, g]) => [
      a,
      g.out.length ? `${a} is not signed in on ${g.out.join(', ')}` : `whether ${a} is signed in is not checked yet; Check the env on Workers`,
    ]),
  )
}

// Rooms are kept as projects are; most of what lists projects means those
// that are not rooms.
export const onlyProjects = (ps: Project[] | undefined) => (ps ?? []).filter((p) => !p.room)
export const onlyRooms = (ps: Project[] | undefined) => (ps ?? []).filter((p) => p.room)

// fitting are the personas a project or a room may have.
export const fitting = (p: Project, personas: Persona[]) => personas.filter((x) => x.company === p.room)

// members are the lead and its team, with their personas where known.
export function members(p: Project, personas: Persona[]): { name: string; lead: boolean; persona?: Persona }[] {
  return [p.persona, ...(p.team ?? [])].map((name, i) => ({ name, lead: i === 0, persona: personas.find((x) => x.name === name) }))
}

// slackLink opens a channel, or a thread in it, in Slack; '' when the
// channel is known by its name only.
export function slackLink(channel: string, thread = ''): string {
  if (!/^[CGD][A-Z0-9]{6,}$/.test(channel)) return ''
  return `https://slack.com/app_redirect?channel=${channel}${thread ? `&message_ts=${thread}` : ''}`
}
