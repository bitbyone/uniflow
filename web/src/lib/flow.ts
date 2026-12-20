// A project's flow as the editor has it: its YAML, read; laid out as a
// graph; and changed, by the graph's forms, in the text itself, so that
// what the person wrote, comments too, stays (ADR 0019).
import { parseDocument, type Document } from 'yaml'

export interface FlowStep {
  persona?: string
  free?: boolean
  do?: string
  ask?: string
  options?: string[]
  outcomes?: string[]
  on?: Record<string, string>
  next?: string
  max_visits?: number
  on_max?: string
  model?: string
  effort?: string
}

export interface FlowDef {
  name?: string
  description?: string
  start?: string
  steps?: Record<string, FlowStep | null>
}

export const DONE = 'done'
export const FAIL = 'fail'
export const ASK = 'ask'

export type StepKind = 'agent' | 'free' | 'ask'

// text is a document as the person wrote it: no line folded, lists as
// they were.
export const text = (doc: Document) => doc.toString({ lineWidth: 0, flowCollectionPadding: false })

export const kindOf = (s: FlowStep | null | undefined): StepKind => (s?.ask !== undefined ? 'ask' : s?.free ? 'free' : 'agent')

// read is the flow a text says, or why it says none.
export function read(source: string): { def?: FlowDef; doc?: Document; error?: string } {
  const doc = parseDocument(source)
  if (doc.errors.length) return { doc, error: doc.errors[0].message }
  const def = (doc.toJS() ?? {}) as FlowDef
  return { def, doc }
}

export interface Node {
  id: string
  kind: StepKind | 'end'
  step?: FlowStep
  rank: number
  col: number
}

export interface Arrow {
  from: string
  to: string
  label: string
  back: boolean
}

// layout puts each step at its distance from the start, the ends below
// them all; an arrow that goes back up is a loop.
export function layout(def: FlowDef): { nodes: Node[]; arrows: Arrow[]; ranks: number } {
  const steps = def.steps ?? {}
  const names = Object.keys(steps)
  const arrows: Arrow[] = []
  for (const [name, s] of Object.entries(steps)) {
    if (!s) continue
    for (const [outcome, to] of Object.entries(s.on ?? {})) arrows.push({ from: name, to, label: outcome, back: false })
    if (s.next || !Object.keys(s.on ?? {}).length) arrows.push({ from: name, to: s.next || DONE, label: s.on ? 'otherwise' : '', back: false })
    if (s.on_max && s.on_max !== ASK) arrows.push({ from: name, to: s.on_max, label: `after ${s.max_visits ?? '?'}`, back: false })
  }
  const rank = new Map<string, number>()
  const start = def.start && steps[def.start] !== undefined ? def.start : names[0]
  if (start !== undefined) {
    rank.set(start, 0)
    const queue = [start]
    while (queue.length) {
      const at = queue.shift()!
      for (const a of arrows.filter((x) => x.from === at)) {
        if (!rank.has(a.to) && a.to !== DONE && a.to !== FAIL) {
          rank.set(a.to, rank.get(at)! + 1)
          queue.push(a.to)
        }
      }
    }
  }
  let deepest = Math.max(-1, ...rank.values())
  for (const n of names) if (!rank.has(n)) rank.set(n, ++deepest)
  const ends = [DONE, FAIL].filter((e) => arrows.some((a) => a.to === e))
  for (const e of ends) rank.set(e, deepest + 1)
  for (const a of arrows) a.back = (rank.get(a.to) ?? 0) <= (rank.get(a.from) ?? 0)

  const cols = new Map<number, number>()
  const nodes: Node[] = []
  for (const id of [...names, ...ends]) {
    const r = rank.get(id)!
    const col = cols.get(r) ?? 0
    cols.set(r, col + 1)
    nodes.push({ id, kind: id === DONE || id === FAIL ? 'end' : kindOf(steps[id]), step: steps[id] ?? undefined, rank: r, col })
  }
  return { nodes, arrows, ranks: deepest + 2 }
}

// The edits the graph's forms make, each in the text's document.

export function setField(doc: Document, step: string, field: keyof FlowStep, value: unknown) {
  const empty = value === undefined || value === '' || value === false || (Array.isArray(value) && !value.length)
  if (empty) doc.deleteIn(['steps', step, field])
  else doc.setIn(['steps', step, field], value)
}

export function setKind(doc: Document, step: string, kind: StepKind, persona: string) {
  const s = (doc.getIn(['steps', step]) ? (doc.toJS() as FlowDef).steps?.[step] : undefined) ?? {}
  if (kind === 'ask') {
    for (const f of ['persona', 'free', 'do', 'outcomes', 'model', 'effort'] as const) doc.deleteIn(['steps', step, f])
    doc.setIn(['steps', step, 'ask'], s.ask || 'Go on?')
    if (!s.options?.length) doc.setIn(['steps', step, 'options'], ['yes', 'no'])
    return
  }
  for (const f of ['ask', 'options'] as const) doc.deleteIn(['steps', step, f])
  if (!s.persona) doc.setIn(['steps', step, 'persona'], persona)
  if (!s.do) doc.setIn(['steps', step, 'do'], 'What this step is to do.')
  setField(doc, step, 'free', kind === 'free')
}

export function setOn(doc: Document, step: string, outcome: string, to: string) {
  if (to) doc.setIn(['steps', step, 'on', outcome], to)
  else doc.deleteIn(['steps', step, 'on', outcome])
  const on = doc.getIn(['steps', step, 'on']) as { items?: unknown[] } | undefined
  if (on && !on.items?.length) doc.deleteIn(['steps', step, 'on'])
}

// addStep adds a persona's step, named after the ones there; the start
// when it is the first.
export function addStep(doc: Document, persona: string): string {
  const def = (doc.toJS() ?? {}) as FlowDef
  let name = 'step'
  for (let i = 2; def.steps && name in def.steps; i++) name = `step${i}`
  if (!doc.has('steps')) doc.set('steps', doc.createNode({}))
  doc.setIn(['steps', name], doc.createNode({ persona, do: 'What this step is to do.' }))
  if (!def.start) doc.set('start', name)
  return name
}

// removeStep removes a step, and whatever went to it now goes nowhere,
// for the person to point elsewhere.
export function removeStep(doc: Document, step: string) {
  doc.deleteIn(['steps', step])
  const def = (doc.toJS() ?? {}) as FlowDef
  for (const [name, s] of Object.entries(def.steps ?? {})) {
    if (!s) continue
    for (const [o, to] of Object.entries(s.on ?? {})) if (to === step) setOn(doc, name, o, '')
    if (s.next === step) doc.deleteIn(['steps', name, 'next'])
    if (s.on_max === step) doc.deleteIn(['steps', name, 'on_max'])
  }
  if (def.start === step) doc.set('start', Object.keys(def.steps ?? {})[0] ?? '')
}

// renameStep renames a step and every way to it.
export function renameStep(doc: Document, from: string, to: string) {
  const def = (doc.toJS() ?? {}) as FlowDef
  if (!to || to === from || (def.steps && to in def.steps)) return
  const node = doc.getIn(['steps', from], true)
  doc.deleteIn(['steps', from])
  doc.setIn(['steps', to], node)
  for (const [name, s] of Object.entries(def.steps ?? {})) {
    const at = name === from ? to : name
    if (!s) continue
    for (const [o, t] of Object.entries(s.on ?? {})) if (t === from) doc.setIn(['steps', at, 'on', o], to)
    if (s.next === from) doc.setIn(['steps', at, 'next'], to)
    if (s.on_max === from) doc.setIn(['steps', at, 'on_max'], to)
  }
  if (def.start === from) doc.set('start', to)
}
