// What waits for the person anywhere in uniflow: agents' questions, plans
// to decide on, and what the machines lack for those who work there.
import { notSignedIn } from './project.ts'
import type { Ask, Gap, Now, Persona, Plan, Project, Worker } from './types'

export interface Lack {
  worker: string
  gap: Gap
  // The personas that cannot start for it.
  stops: Persona[]
}

export function waiting(now?: Now, plans: Plan[] = [], workers: Worker[] = [], personas: Persona[] = [], projects: Project[] = []) {
  const proposed = plans.filter((p) => p.state === 'proposed')
  // A plan's question is answered on the plan, where one sees what it does.
  const asks: Ask[] = (now?.asks ?? []).filter((a) => !proposed.some((p) => p.question_id === a.question.id))
  const lacks: Lack[] = workers.flatMap((w) =>
    (w.gaps ?? []).flatMap((gap) => {
      if (gap.kind === 'unchecked') return []
      // An env no one works in and an agent no one is are left alone.
      const here = projects.filter((p) => p.env === gap.env)
      if (gap.env && !here.length) return []
      if (gap.kind !== 'sign_in') return [{ worker: w.id, gap, stops: [] }]
      if (!notSignedIn(workers, gap.env!).has(gap.subject!)) return []
      const names = new Set(here.flatMap((p) => [p.persona, ...(p.team ?? [])]))
      const stops = personas.filter((p) => p.agent === gap.subject && names.has(p.name))
      return stops.length ? [{ worker: w.id, gap, stops }] : []
    }),
  )
  const joining = workers.filter((w) => !w.approved)
  return { asks, plans: proposed, lacks, joining, count: asks.length + proposed.length + lacks.length + joining.length }
}
