// What the block editor knows of levels and blocks (ADR 0028): where a
// list is, what it is called, and the changes the person makes.
import type { Block, BlockChange, BlockKind, BlockNode, Layout, Level, Persona, Project } from '#lib/types.ts'

export const kindIcon: Record<BlockKind, string> = { text: 'align-left', group: 'layer-group', skill: 'wand-magic-sparkles', doc: 'book', mcp: 'plug' }
export const kindName: Record<BlockKind, string> = { text: 'Instructions', group: 'Group', skill: 'Skill', doc: 'Document', mcp: 'MCP server' }

export const sameLevel = (a: Level | null | undefined, b: Level | null | undefined) => !!a && !!b && a.persona === b.persona && a.project_id === b.project_id

// Which of the four a level is, for its colour.
export type LevelKind = 'company' | 'persona' | 'project' | 'here'
export function levelKind(l: Level): LevelKind {
  if (!l.project_id) return l.persona ? 'persona' : 'company'
  return l.persona ? 'here' : 'project'
}

export interface Names {
  personas: Persona[]
  projects: Project[]
}

const personaName = (n: Names, name: string) => n.personas.find((p) => p.name === name)?.display_name ?? name
const projectName = (n: Names, id: number) => n.projects.find((p) => p.id === id)?.name ?? `project ${id}`
const isRoom = (n: Names, id: number) => !!n.projects.find((p) => p.id === id)?.room

export function levelName(l: Level, n: Names): string {
  switch (levelKind(l)) {
    case 'company':
      return 'Company, for everyone'
    case 'persona':
      return personaName(n, l.persona)
    case 'project':
      return `${projectName(n, l.project_id)}, ${isRoom(n, l.project_id) ? 'for the room' : 'for the team'}`
    case 'here':
      return `Only ${personaName(n, l.persona)} in ${projectName(n, l.project_id)}`
  }
}

// Where a level's blocks are changed.
export function levelHref(l: Level): string {
  const name = encodeURIComponent(l.persona)
  switch (levelKind(l)) {
    case 'company':
      return '/company'
    case 'persona':
      return `/company/personas/${name}`
    case 'project':
      return `/projects/${l.project_id}/everyone`
    case 'here':
      return `/projects/${l.project_id}/team/${name}`
  }
}

// A container is a level's list ('list') or a group, by its block's id.
export type Container = 'list' | number

export class Blocks {
  constructor(
    readonly layout: Layout,
    readonly own: Level,
  ) {}

  get all(): Block[] {
    return this.layout.blocks ?? []
  }
  block(id: number): Block | undefined {
    return this.all.find((b) => b.id === id)
  }
  list(l: Level = this.own): number[] {
    return (this.layout.lists ?? []).find((x) => sameLevel(x, l))?.blocks ?? []
  }
  items(c: Container): number[] {
    return c === 'list' ? this.list() : (this.block(c)?.blocks ?? [])
  }
  override(id: number) {
    return (this.layout.overrides ?? []).find((o) => sameLevel(o, this.own) && o.block_id === id)
  }
  // A block of this level's project, or the company's from the company and
  // a persona.
  mine(b: Block): boolean {
    return b.project_id === this.own.project_id
  }
  fits(b: Block): boolean {
    return b.project_id === 0 || b.project_id === this.own.project_id
  }
  // Whether a group holds a block, through other groups too.
  holds(group: number, id: number, seen = new Set<number>()): boolean {
    if (seen.has(group)) return false
    seen.add(group)
    return (this.block(group)?.blocks ?? []).some((k) => k === id || this.holds(k, id, seen))
  }
  // Where a block is placed: the levels and the groups.
  usedIn(id: number, n: Names): string[] {
    return [
      ...(this.layout.lists ?? []).filter((l) => l.blocks.includes(id)).map((l) => levelName(l, n)),
      ...this.all.filter((b) => b.blocks?.includes(id)).map((b) => b.name),
    ]
  }

  // insert places a block, a new one with an id below 0, in a container.
  insert(c: Container, b: Block, at = this.items(c).length): BlockChange | string {
    const now = this.items(c)
    if (now.includes(b.id)) return `${b.name || 'It'} is there already.`
    if (c !== 'list' && (b.id === c || this.holds(b.id, c))) return 'A group cannot hold itself.'
    const next = [...now]
    next.splice(at, 0, b.id)
    // A new one is of the project its container is.
    const made = b.id < 0 ? [{ ...b, project_id: c === 'list' ? this.own.project_id : this.block(c)!.project_id }] : []
    return merge({ blocks: made }, this.set(c, next))
  }

  // set is the change that makes a container hold these.
  set(c: Container, ids: number[]): BlockChange {
    if (c === 'list') return { lists: [{ ...this.own, blocks: ids }] }
    const g = this.block(c)!
    return { blocks: [{ ...g, blocks: ids }] }
  }
  // move takes a block from one container to a place in another, or the
  // same; at is where it goes in the target as it is now.
  move(id: number, from: Container, to: Container, at: number): BlockChange | string {
    if (to !== 'list' && (to === id || this.holds(id, to))) return 'A group cannot hold itself.'
    const src = this.items(from)
    if (from === to) {
      const i = src.indexOf(id)
      if (at === i || at === i + 1) return ''
      const next = src.filter((x) => x !== id)
      next.splice(at > i ? at - 1 : at, 0, id)
      return this.set(from, next)
    }
    const dst = this.items(to)
    if (dst.includes(id)) return `${this.block(id)?.name || 'It'} is there already.`
    const next = [...dst]
    next.splice(at, 0, id)
    return merge(this.set(from, src.filter((x) => x !== id)), this.set(to, next))
  }
}

export function merge(...cs: BlockChange[]): BlockChange {
  const out: Required<BlockChange> = { blocks: [], lists: [], overrides: [], delete: [] }
  for (const c of cs) {
    out.blocks.push(...(c.blocks ?? []))
    out.lists.push(...(c.lists ?? []))
    out.overrides.push(...(c.overrides ?? []))
    out.delete.push(...(c.delete ?? []))
  }
  return out
}

// Written is a new text or group as the person writes it.
export interface Written {
  name: string
  text: string
  heading: boolean
  library: boolean
}

export const newBlock = (kind: BlockKind, project_id: number, fields: Partial<Block> = {}): Block => ({
  id: -1, kind, project_id, name: '', text: '', blocks: kind === 'group' ? [] : null, heading: false, library: false,
  item_id: 0, source_id: 0, server_id: 0, tools: null, ...fields,
})

// What a row says under a block's name.
export function about(n: BlockNode, b: Block, levelOf: (l: Level) => string, own: Level): string {
  if (n.off_at) return sameLevel(n.off_at, own) ? 'Turned off here' : `Turned off in ${levelOf(n.off_at)}`
  if (n.repeated) return 'Given above already, so not again'
  switch (b.kind) {
    case 'group':
      return `${b.blocks?.length ?? 0} blocks`
    case 'text':
      return b.text.replace(/^#.*\n/, '').replace(/\s+/g, ' ').slice(0, 140)
    case 'doc':
      return b.source_id ? 'A folder, read when needed' : 'Read when needed'
    case 'skill':
      return 'Listed, loaded when needed'
    case 'mcp':
      return b.tools ? `${b.tools.length} tools` : 'All allowed tools'
  }
}
