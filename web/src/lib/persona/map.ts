// A persona in a project as a map: where what it is given comes from, what
// that is, and who gets it.
import { kindIcon, sourceName } from '#lib/knowledge.ts'
import type { KnowledgeChoice, KnowledgeKind, MCPChoice, MCPRegistry, PartKind, PersonaPreview, PromptPart, Registry } from '#lib/types.ts'

// Scope is how widely something is given.
export type Scope = 'builtin' | 'everywhere' | 'team' | 'here'
export const scopeName: Record<Scope, string> = { builtin: 'built in', everywhere: 'in every project', team: 'the whole team', here: 'only here' }
export const scopeOf = (a: { persona: string; project_id: number }): Scope => (!a.project_id ? 'everywhere' : a.persona ? 'here' : 'team')

// The parts of the prompt that say how uniflow works, not the person's.
export const builtin: PartKind[] = ['task', 'thread', 'work', 'team', 'operator', 'step']
export const partName: Record<PartKind, string> = {
  instructions: 'Instructions', project: 'In this project', task: 'The task', thread: 'The conversation', work: 'How to work',
  team: 'The team', operator: 'Planning configuration', step: 'The step', skills: 'Skills', docs: 'Documents', always: 'Documents always in the prompt', mcp: 'MCP servers',
}
// Where the text of uniflow's a part is made with is changed.
export const textHref = (p: PromptPart) => `/personas/texts?text=${p.said}`
export const tokensOf = (p: PersonaPreview, kinds: PartKind[]) => p.parts.filter((x) => kinds.includes(x.kind)).reduce((n, x) => n + x.tokens, 0)

export interface MapNode {
  id: string
  icon: string
  title: string
  sub: string
  scope: Scope
  tokens?: number
  onUse?: number
  // It does not get in; sub says why.
  out?: boolean
  // Nothing yet, there to be filled.
  empty?: boolean
}
export type Section = 'told' | 'skill' | 'doc' | 'mcp'
export interface PersonaMap {
  sources: MapNode[]
  sections: { id: Section; title: string; nodes: MapNode[] }[]
  // From a source to what comes from it.
  edges: { from: string; to: string; scope: Scope; out: boolean }[]
}

// Of a source more than these show as one node.
const fold = 6

export const host = (url: string) => (URL.canParse(url) ? new URL(url).host : url)

export function personaMap(p: PersonaPreview, registry?: Registry, servers?: MCPRegistry): PersonaMap {
  const sources: MapNode[] = []
  const edges: PersonaMap['edges'] = []
  const from = (source: MapNode, to: MapNode) => {
    if (!sources.some((s) => s.id === source.id)) sources.push(source)
    edges.push({ from: source.id, to: to.id, scope: to.scope, out: !!to.out })
    return to
  }

  const told = [
    from({ id: 'src:uniflow', icon: 'industry', title: 'uniflow', sub: 'the same for everyone', scope: 'builtin' },
      { id: 'uniflow', icon: 'gear', title: 'How uniflow works', sub: p.parts.some((x) => x.kind === 'team') ? 'the task, its tools, the team' : 'the task and its tools', scope: 'builtin', tokens: tokensOf(p, builtin) }),
    from({ id: 'src:persona', icon: 'user', title: p.persona.display_name, sub: 'the persona, in every project', scope: 'everywhere' },
      { id: 'own', icon: 'pen', title: 'Instructions', sub: scopeName.everywhere, scope: 'everywhere', tokens: tokensOf(p, ['instructions']) }),
    from({ id: 'src:project', icon: 'folder-open', title: 'This project', sub: 'only here', scope: 'here' },
      { id: 'here', icon: 'pen', title: 'Extra instructions', sub: p.instructions ? scopeName.here : 'none yet, only for this project', scope: 'here', tokens: tokensOf(p, ['project']), empty: !p.instructions }),
  ]

  const sourceNode = (c: KnowledgeChoice): MapNode => {
    const s = registry?.sources?.find((s) => s.id === c.source_id)
    if (!s) return { id: 'src:written', icon: 'pen', title: 'Written in uniflow', sub: 'no repository', scope: 'builtin' }
    return { id: `src:${s.id}`, icon: 'code-branch', title: sourceName(s), sub: s.update ? 'an update waits' : `${s.ref || 'default branch'} · ${s.commit.slice(0, 7)}`, scope: 'builtin' }
  }
  const knowledge = (kind: KnowledgeKind) => {
    const all = p.knowledge.filter((c) => c.kind === kind)
    const nodes: MapNode[] = []
    for (const source of new Set(all.map((c) => c.source_id))) {
      const its = all.filter((c) => c.source_id === source)
      if (source && its.length > fold) {
        const got = its.filter((c) => !c.instead_of)
        nodes.push(from(sourceNode(its[0]), {
          id: `group:${kind}:${source}`, icon: kindIcon[kind], title: `${got.length} ${kind === 'skill' ? 'skills' : 'documents'}`, sub: its.map((c) => c.name).join(', '),
          scope: choiceScope(its[0], registry), tokens: sum(got.map((c) => c.tokens)), onUse: sum(got.map((c) => c.on_use)),
        }))
        continue
      }
      for (const c of its) nodes.push(from(sourceNode(c), itemNode(c, registry)))
    }
    return nodes
  }
  const mcp = p.mcp.map((c) => {
    const s = servers?.servers?.find((s) => s.id === c.server_id)
    const scope = choiceScope(c, servers)
    return from({ id: `src:mcp:${c.server_id}`, icon: 'server', title: host(s?.url ?? ''), sub: 'MCP server', scope: 'builtin' }, {
      id: `mcp:${c.server_id}`, icon: 'plug', title: c.name, scope, out: c.left_out !== '',
      sub: c.left_out || `${scopeName[scope]} · ${c.tools?.length ?? 0} of ${c.allowed} tools`, tokens: c.left_out ? undefined : c.tokens,
    })
  })
  return {
    sources, edges,
    sections: [
      { id: 'told', title: 'What it is told', nodes: told },
      { id: 'skill', title: 'Skills', nodes: knowledge('skill') },
      { id: 'doc', title: 'Documents', nodes: knowledge('doc') },
      { id: 'mcp', title: 'MCP servers', nodes: mcp },
    ],
  }
}

export function itemNode(c: KnowledgeChoice, registry?: Registry): MapNode {
  const scope = choiceScope(c, registry)
  return {
    id: `item:${c.item_id}`, icon: kindIcon[c.kind], title: c.name, scope, out: c.instead_of !== 0,
    sub: c.instead_of ? 'another of its name is given more narrowly' : [scopeName[scope], c.always ? 'always in the prompt' : c.description].filter(Boolean).join(' · '),
    tokens: c.instead_of ? undefined : c.tokens, onUse: c.on_use,
  }
}

// choiceScope is the scope of the assignment that counts, the narrowest.
export function choiceScope(c: KnowledgeChoice | MCPChoice, r?: { assignments: { id: number; persona: string; project_id: number }[] | null }): Scope {
  const a = r?.assignments?.find((a) => a.id === c.assignments[0])
  return a ? scopeOf(a) : 'here'
}

export const sum = (ns: number[]) => ns.reduce((a, b) => a + b, 0)

// Placed is the map laid out in a width: three columns, or on a phone one,
// without the sources.
export interface Placed {
  height: number
  nodes: (MapNode & { x: number; y: number; w: number })[]
  titles: { id: Section; title: string; x: number; y: number; w: number; empty: boolean }[]
  edges: { d: string; from: string; to: string; scope: Scope; out: boolean }[]
}
export const nodeHeight = 54
const step = nodeHeight + 10
const titleHeight = 36

export function place(m: PersonaMap, who: MapNode[], width: number): Placed {
  const narrow = width < 620
  const gap = narrow ? 0 : Math.min(90, width * 0.08)
  const room = width - 2 * gap
  const cols = narrow ? [0, width, width] : [room * 0.28, room * 0.44, room * 0.28]
  const x = narrow ? [0, 0, 0] : [0, cols[0] + gap, cols[0] + cols[1] + 2 * gap]
  const out: Placed = { height: 0, nodes: [], titles: [], edges: [] }

  let y = 0
  if (narrow) {
    for (const n of who) {
      out.nodes.push({ ...n, x: 0, y, w: width })
      y += step
    }
  }
  const top = y
  for (const s of m.sections) {
    out.titles.push({ id: s.id, title: s.title, x: x[1], y, w: cols[1], empty: !s.nodes.length })
    y += titleHeight
    for (const n of s.nodes) {
      out.nodes.push({ ...n, x: x[1], y, w: cols[1] })
      y += step
    }
    if (!s.nodes.length) y += titleHeight
  }
  out.height = y
  if (narrow) return out

  // Each source beside the middle of what comes from it, none over another.
  const at = (id: string) => out.nodes.find((n) => n.id === id)!
  let free = top
  const wanted = m.sources.map((s) => {
    const ys = m.edges.filter((e) => e.from === s.id).map((e) => at(e.to).y)
    return { s, y: sum(ys) / ys.length }
  }).sort((a, b) => a.y - b.y)
  for (const { s, y } of wanted) {
    const sy = Math.max(free, y)
    out.nodes.push({ ...s, x: x[0], y: sy, w: cols[0] })
    free = sy + step
  }
  const whoTop = Math.min(titleHeight + 1.5 * step, Math.max(0, (out.height - who.length * step * 1.4) / 2))
  who.forEach((n, i) => out.nodes.push({ ...n, x: x[2], y: whoTop + i * step * 1.4, w: cols[2] }))
  out.height = Math.max(out.height, free, whoTop + who.length * step * 1.4)

  const curve = (a: string, b: string) => {
    const [p, r] = [at(a), at(b)]
    const [x1, y1, x2, y2] = [p.x + p.w, p.y + nodeHeight / 2, r.x, r.y + nodeHeight / 2]
    const mx = (x1 + x2) / 2
    return `M${x1},${y1} C${mx},${y1} ${mx},${y2} ${x2},${y2}`
  }
  for (const e of m.edges) out.edges.push({ ...e, d: curve(e.from, e.to) })
  for (const n of m.sections.flatMap((s) => s.nodes)) {
    if (!n.out && !n.empty) out.edges.push({ d: curve(n.id, who[0].id), from: n.id, to: who[0].id, scope: n.scope, out: false })
  }
  for (let i = 1; i < who.length; i++) {
    const [a, b] = [at(who[i - 1].id), at(who[i].id)]
    out.edges.push({ d: `M${a.x + a.w / 2},${a.y + nodeHeight} L${b.x + b.w / 2},${b.y}`, from: a.id, to: b.id, scope: 'builtin', out: false })
  }
  return out
}
