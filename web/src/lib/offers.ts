// What the workers' agents let a run choose, put together from every env
// with uniflow's kit: a persona picks its agent, model and effort from it.
import type { Offer, Persona, Worker } from '#lib/types.ts'

export interface Offered {
  models: Offer[]
  efforts: Offer[]
  // Which the agent takes when none is chosen, where it says.
  model?: string
  effort?: string
  // Whether any env said what the agent offers.
  asked: boolean
}

export function offered(workers: Worker[]): Map<string, Offered> {
  const out = new Map<string, Offered>()
  const add = (list: Offer[], more: Offer[] = []) => {
    for (const o of more) if (!list.some((x) => x.value === o.value)) list.push(o)
  }
  for (const w of workers) {
    for (const e of w.status?.machine?.envs ?? []) {
      if (!e.kit) continue
      for (const a of e.agents ?? []) {
        if (!out.has(a)) out.set(a, { models: [], efforts: [], asked: false })
      }
      for (const o of e.offers ?? []) {
        const got = out.get(o.agent) ?? { models: [], efforts: [], asked: false }
        if (o.models || o.efforts) got.asked = true
        add(got.models, o.models)
        add(got.efforts, o.efforts)
        got.model ??= o.model
        got.effort ??= o.effort
        out.set(o.agent, got)
      }
    }
  }
  return out
}

// What of a persona no worker offers: an agent no env has, or a model or
// effort its agent does not offer.
export function unoffered(p: Pick<Persona, 'agent' | 'model' | 'effort'>, offers: Map<string, Offered>): string[] {
  const o = offers.get(p.agent)
  if (!o) return offers.size ? [`no worker's env has the agent ${p.agent}`] : []
  if (!o.asked) return []
  const out: string[] = []
  if (p.model && !o.models.some((m) => m.value === p.model)) out.push(`${p.agent} offers no model ${p.model}`)
  if (p.effort && !o.efforts.some((m) => m.value === p.effort)) out.push(`${p.agent} offers no effort ${p.effort}`)
  return out
}

export const label = (o: Offer) => (o.name && o.name !== o.value ? `${o.name} (${o.value})` : o.value)
