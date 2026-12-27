// The blocks there are to place: instructions and groups kept among them,
// folders and documents, skills, and MCP servers.
import { sourceName } from '#lib/knowledge.ts'
import { usable } from '#lib/mcp.ts'
import type { Block, BlockKind, BlockNode, BlockTree, Item, Level, MCPServer, Registry, Source } from '#lib/types.ts'
import { kindIcon, kindName, newBlock, sameLevel, type Blocks } from './blocks.ts'
import { fuzzy, type Hit } from './fuzzy.ts'

export interface Thing {
  key: string
  kind: BlockKind
  name: string
  about: string
  icon: string
  project_id: number
  // What to place: the block itself, or a new one that gives the thing.
  block: Block
  item?: Item
  source?: Source
  server?: MCPServer
  // A document of a folder: found by searching, not listed.
  inside?: boolean
}

export const what = (t: Thing) => (t.source && t.kind === 'doc' ? 'Folder' : t.source ? 'Skills' : kindName[t.kind])

const count = (n: number, one: string) => `${n} ${one}${n === 1 ? '' : 's'}`

export function things(bs: Blocks, registry?: Registry, servers?: MCPServer[] | null): Thing[] {
  const seen = (p: number) => p === 0 || p === bs.own.project_id
  const sources = (registry?.sources ?? []).filter((s) => seen(s.project_id))
  const items = (registry?.items ?? []).filter((i) => seen(i.project_id))
  const of = (s: Source) => items.filter((i) => i.source_id === s.id).length
  const item = (i: Item): Thing => {
    const from = sources.find((s) => s.id === i.source_id)
    return {
      key: `i${i.id}`, kind: i.kind, name: i.name, about: from && i.kind === 'doc' ? `in ${from.name}${i.description ? ` · ${i.description}` : ''}` : i.description,
      icon: kindIcon[i.kind], project_id: i.project_id, item: i, inside: i.kind === 'doc' && i.source_id > 0, block: newBlock(i.kind, i.project_id, { item_id: i.id }),
    }
  }
  return [
    ...bs.all.filter((b) => b.library && (b.kind === 'text' || b.kind === 'group') && seen(b.project_id)).map((b) => ({
      key: `b${b.id}`, kind: b.kind, name: b.name, icon: kindIcon[b.kind], project_id: b.project_id, block: b,
      about: b.kind === 'group' ? (b.blocks ?? []).map((k) => bs.block(k)?.name).join(', ') || 'Empty' : b.text.replace(/\s+/g, ' ').slice(0, 160),
    })),
    ...sources.filter((s) => s.kind === 'doc').map((s) => ({
      key: `s${s.id}`, kind: s.kind, name: s.name, icon: 'folder', project_id: s.project_id, source: s, block: newBlock(s.kind, s.project_id, { source_id: s.id }),
      about: [s.description, count(of(s), 'document'), sourceName(s)].filter(Boolean).join(' · '),
    })),
    ...items.filter((i) => i.kind === 'doc').map(item),
    ...items.filter((i) => i.kind === 'skill').map(item),
    ...sources.filter((s) => s.kind === 'skill').map((s) => ({
      key: `s${s.id}`, kind: s.kind, name: `All of ${sourceName(s)}`, icon: kindIcon.skill, project_id: s.project_id, source: s,
      block: newBlock(s.kind, s.project_id, { source_id: s.id }), about: `${count(of(s), 'skill')}, those added later too`,
    })),
    ...(servers ?? []).filter((s) => seen(s.project_id)).map((s) => ({
      key: `m${s.id}`, kind: 'mcp' as const, name: s.name, icon: kindIcon.mcp, project_id: s.project_id, server: s, block: newBlock('mcp', s.project_id, { server_id: s.id }),
      about: `${s.tools.filter(usable).length} of ${count(s.tools.length, 'tool')} allowed · ${s.url}`,
    })),
  ]
}

// gives says whether a block is this, or gives it.
export function gives(b: Block, t: Thing): boolean {
  if (t.item) return b.item_id === t.item.id || (t.item.source_id > 0 && b.source_id === t.item.source_id)
  if (t.source) return b.source_id === t.source.id
  if (t.server) return b.server_id === t.server.id
  return b.id === t.block.id
}

// hadFrom says where a level gets a thing from already, '' when it does not.
export function hadFrom(levels: BlockTree['levels'], t: Thing, own: Level, levelOf: (l: Level) => string): string {
  const inside = (nodes: BlockNode[]): string => {
    for (const n of nodes) {
      if (n.off_at || n.repeated || n.under) continue
      if (gives(n.block, t)) return n.path.length ? `from ${n.path.at(-1)}` : sameLevel(n.level, own) ? 'in this list' : `from ${levelOf(n.level)}`
      const from = inside(n.blocks ?? [])
      if (from) return from
    }
    return ''
  }
  return levels.map((l) => inside(l.nodes)).find(Boolean) ?? ''
}

// found are the things that match, the best first; without a search, all
// but what is inside of folders.
export function found(all: Thing[], search: string, kind: BlockKind | ''): { thing: Thing; hit: Hit }[] {
  const text = search.trim()
  const out: { thing: Thing; hit: Hit }[] = []
  for (const thing of all) {
    if ((kind && thing.kind !== kind) || (!text && thing.inside)) continue
    const hit = fuzzy(text, thing.name) ?? (thing.about.toLowerCase().includes(text.toLowerCase()) ? { score: -100, at: [] } : null)
    if (hit) out.push({ thing, hit })
  }
  return text ? out.sort((a, b) => b.hit.score - a.hit.score) : out
}
