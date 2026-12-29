// A thread's events laid out as a sequence: a lane for the person, each
// persona and uniflow; a row for each step; an arrow for what went from
// one to another, a dot for what one did alone, and a bar for each run.
import type { ThreadEvent } from '#lib/types.ts'

export interface Lane {
  id: string
  label: string
  kind: 'human' | 'agent' | 'system'
  // Its color slot, 1-8, by the persona's place on the team; 0 is neutral.
  slot: number
  lead: boolean
}

export interface Step {
  event: ThreadEvent
  row: number
  // An arrow between lanes, a dot on one, or a divider across all.
  shape: 'arrow' | 'dot' | 'divider'
  from: string
  to?: string
  // What it is, in a word: hands over, hands back, note, asks, answers…
  verb: string
  label: string
}

export interface Bar {
  lane: string
  runId: number
  from: number
  to: number
  open: boolean
  state: string
}

export interface Edge {
  from: string
  to: string
  count: number
  verbs: Record<string, number>
}

export interface Shown {
  tools: boolean
  turns: boolean
  runs: boolean
}

// Tools whose call the message it made already shows.
const said = new Set(['delegate', 'send_message', 'ask_human', 'finish'])

export const PERSON = 'person'
export const UNIFLOW = 'uniflow'

const stateWords: Record<string, string> = {
  QUEUED: 'queued', RUNNING: 'at work', WAITING_HUMAN: 'waiting for you', DONE: 'done', FAILED: 'failed',
}

export function trace(events: ThreadEvent[], lead: string, team: string[], shown: Shown) {
  const asker = new Map<number, string>()
  const steps: Step[] = []
  const used = new Set<string>()
  const runLane = new Map<number, string>()
  const bars = new Map<number, Bar>()

  const laneOf = (e: ThreadEvent) => (e.actor_kind === 'human' ? PERSON : e.actor_kind === 'system' ? UNIFLOW : e.actor)
  const push = (s: Omit<Step, 'row'>) => {
    used.add(s.from)
    if (s.to) used.add(s.to)
    steps.push({ ...s, row: steps.length })
  }

  for (const e of events) {
    const d = e.data ?? {}
    const from = laneOf(e)
    switch (e.kind) {
      case 'thread.state': {
        const to = String(d.to ?? '')
        const word = e.actor_kind === 'human' ? `opened by ${e.actor}` : stateWords[to] ?? to.toLowerCase()
        push({ event: e, shape: 'divider', from: PERSON, verb: 'thread', label: word })
        break
      }
      case 'message': {
        const kind = String(d.kind ?? '')
        const qid = typeof d.question_id === 'number' ? d.question_id : undefined
        let to = e.target || ''
        let verb = { handoff: 'hands over', result: 'hands back', note: 'writes' }[kind] ?? 'says'
        if (from === PERSON) {
          if (qid !== undefined && asker.has(qid)) {
            to = asker.get(qid)!
            verb = 'answers'
          } else {
            to = to || lead
            verb = 'writes'
          }
        } else if (from === UNIFLOW) {
          to = to || PERSON
        } else if (!to) {
          to = PERSON
          if (qid !== undefined) {
            asker.set(qid, from)
            verb = 'asks'
          }
        }
        push({ event: e, shape: to && to !== from ? 'arrow' : 'dot', from, to, verb, label: String(d.text ?? e.summary) })
        break
      }
      case 'tool': {
        const tool = String(d.tool ?? '')
        if (!shown.tools || said.has(tool)) break
        const failed = typeof d.error === 'string'
        push({ event: e, shape: 'dot', from, verb: failed ? 'tool failed' : 'tool', label: `${tool}${failed ? `: ${d.error}` : ''}` })
        break
      }
      case 'flow.step': {
        const round = Number(d.round ?? 1)
        const who = d.kind === 'ask' ? 'asks you' : d.kind === 'free' ? `${d.persona} leads` : String(d.persona ?? '')
        push({ event: e, shape: 'divider', from: PERSON, verb: 'step', label: `step ${d.step}${round > 1 ? `, round ${round}` : ''} · ${who}` })
        break
      }
      case 'flow.ended':
        push({ event: e, shape: 'divider', from: PERSON, verb: 'flow', label: `flow ${d.flow} ${d.how}` })
        break
      case 'plan':
        push({ event: e, shape: 'dot', from, verb: 'plan', label: e.summary })
        break
      case 'turn':
        if (shown.turns) push({ event: e, shape: 'dot', from, verb: 'turn', label: e.summary })
        break
      case 'run.queued':
        if (e.run_id) runLane.set(e.run_id, e.target || '')
        break
      case 'run.assigned':
        break
      case 'run.started': {
        const lane = e.run_id ? runLane.get(e.run_id) || from : from
        if (e.run_id) bars.set(e.run_id, { lane, runId: e.run_id, from: steps.length, to: steps.length, open: true, state: 'running' })
        if (shown.runs) push({ event: e, shape: 'dot', from: lane, verb: 'starts', label: `on ${d.worker ?? 'a worker'}` })
        else used.add(lane)
        break
      }
      case 'run.ended': {
        const bar = e.run_id ? bars.get(e.run_id) : undefined
        const state = String(d.state ?? '')
        // Its end shows when runs do, and a failure always.
        const marked = shown.runs || state === 'failed'
        if (bar) {
          bar.open = false
          bar.state = state
          bar.to = Math.max(bar.from, steps.length - (marked ? 0 : 1))
        }
        if (marked) {
          push({ event: e, shape: 'dot', from, verb: state === 'failed' ? 'fails' : 'ends', label: String(d.error || d.summary || state) })
        }
        break
      }
    }
  }
  for (const b of bars.values()) {
    if (b.open) b.to = Math.max(b.from, steps.length - 1)
  }

  // The person first, then the team as the project lists it, then any
  // other persona that took part, and uniflow last.
  const order = [lead, ...team.filter((t) => t !== lead)]
  const personas = [...used].filter((u) => u !== PERSON && u !== UNIFLOW)
  personas.sort((a, b) => rank(order, a) - rank(order, b) || a.localeCompare(b))
  const lanes: Lane[] = [{ id: PERSON, label: 'You', kind: 'human', slot: 0, lead: false }]
  for (const p of personas) {
    const i = order.indexOf(p)
    lanes.push({ id: p, label: p, kind: 'agent', slot: i >= 0 && i < 8 ? i + 1 : 0, lead: p === lead })
  }
  if (used.has(UNIFLOW)) lanes.push({ id: UNIFLOW, label: 'uniflow', kind: 'system', slot: 0, lead: false })

  return { lanes, steps, bars: [...bars.values()] }
}

function rank(order: string[], p: string): number {
  const i = order.indexOf(p)
  return i < 0 ? order.length : i
}

// edges are who wrote to whom, and how often, for the graph.
export function edges(steps: Step[]): Edge[] {
  const out = new Map<string, Edge>()
  for (const s of steps) {
    if (s.shape !== 'arrow' || !s.to) continue
    const key = `${s.from}>${s.to}`
    const e = out.get(key) ?? { from: s.from, to: s.to, count: 0, verbs: {} }
    e.count++
    e.verbs[s.verb] = (e.verbs[s.verb] ?? 0) + 1
    out.set(key, e)
  }
  return [...out.values()]
}
