// Mentions in a text, @name or @name/its/path.md, as the server reads them
// (core/knowledge/mention.go).
import type { BlockAgent, Item, Registry, Source } from '#lib/types.ts'

const mention = /(^|[^\p{L}\p{N}_@/.])@([\p{L}\p{N}][\p{L}\p{N}_.-]*(?:\/[\p{L}\p{N}_.-]+)*\/?)/gu

export interface Mention {
  name: string
  kind: 'skill' | 'doc' | 'folder'
  // All it stands for; none when its folder has no such file.
  items: Item[]
}

export function mentions(text: string, registry: Registry | undefined, project: number): Mention[] {
  const all = registry ? mentionsAt(text, registry, project).map((x) => x.mention) : []
  return all.filter((m, i) => all.findIndex((x) => x.name === m.name) === i)
}

// mentionsAt is every one of them, with where it is, its @ too.
export function mentionsAt(text: string, registry: Registry, project: number): { from: number; to: number; mention: Mention }[] {
  const out = []
  for (const m of text.matchAll(mention)) {
    const name = m[2]!.replace(/[.\-/]+$/, '')
    const found = find(name, registry, project)
    const from = m.index + m[1]!.length
    if (found) out.push({ from, to: from + 1 + name.length, mention: { name, ...found } })
  }
  return out
}

function find(name: string, r: Registry, project: number): Omit<Mention, 'name'> | undefined {
  const slash = name.indexOf('/')
  const head = slash < 0 ? name : name.slice(0, slash)
  const rest = slash < 0 ? '' : name.slice(slash + 1)
  const items = r.items ?? []
  for (const at of new Set([project, 0])) {
    const s = (r.sources ?? []).find((s) => s.kind === 'doc' && s.name === head && s.project_id === at)
    if (s) {
      const its = items.filter((i) => i.source_id === s.id)
      if (!rest) return { kind: 'folder', items: its }
      const one = its.filter((i) => i.name === rest)
      if (one.length) return { kind: 'doc', items: one }
      const under = its.filter((i) => i.name.startsWith(`${rest}/`))
      return { kind: under.length ? 'folder' : 'doc', items: under }
    }
    const i = items.find((i) => i.project_id === at && ((i.kind === 'skill' && i.name === name) || (i.kind === 'doc' && !i.source_id && (i.name === name || i.name === `${name}.md`))))
    if (i) return { kind: i.kind, items: [i] }
  }
  return undefined
}

export const lacks = (a: BlockAgent, m: Mention) => m.items.length > 0 && m.items.some((i) => !a.items.includes(i.id))

// What may be mentioned from a text of a project, or of the company.
export function mentionable(r: Registry | undefined, project: number): { name: string; about: string; kind: Mention['kind'] }[] {
  const seen = (x: Source | Item) => x.project_id === 0 || x.project_id === project
  const sources = (r?.sources ?? []).filter((s) => s.kind === 'doc' && seen(s))
  const items = (r?.items ?? []).filter(seen)
  return [
    ...sources.map((s) => ({ name: s.name, about: s.description || 'Folder', kind: 'folder' as const })),
    ...items.filter((i) => i.kind === 'skill' || !i.source_id).map((i) => ({ name: i.name, about: i.description, kind: i.kind })),
    ...sources.flatMap((s) => items.filter((i) => i.source_id === s.id).map((i) => ({ name: `${s.name}/${i.name}`, about: i.description, kind: 'doc' as const }))),
  ]
}
