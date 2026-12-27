// All that a text may name, to click through: kinds of things, the things,
// and what of each there is to say.
import type { Item, Persona, Placeholder, PlaceholderOf, Registry, Source } from '#lib/types.ts'
import { kindIcon } from './blocks.ts'
import { meaning, whose, written } from './placeholders.ts'

export interface Value {
  key: string
  label: string
  about: string
  icon?: string
  persona?: Persona
  // What it puts in the text; a thing puts its name.
  put?: string
  has?: Value[]
}

const kinds: [PlaceholderOf, string, string][] = [
  ['me', whose.me!, 'robot'],
  ['project', whose.project!, 'cubes'],
  ['personas', 'Personas', 'users'],
  ['projects', 'Projects', 'folder'],
  ['rooms', 'Rooms', 'comments'],
  ['mcp', 'MCP servers', kindIcon.mcp],
]

const leaf = (p: Placeholder): Value => ({ key: p.key, label: p.label, about: meaning(p), put: written(p.key) })

export function values(placeholders: Placeholder[], personas: Persona[], registry: Registry | undefined, project: number): Value[] {
  const out: Value[] = kinds.map(([of, label, icon]) => {
    const its = placeholders.filter((p) => p.of === of)
    if (of === 'me' || of === 'project') return { key: of, label, about: '', icon, put: its[0] && written(its[0].key), has: its.map(leaf) }
    const ids = [...new Set(its.map((p) => p.id))]
    return {
      key: of, label, about: '', icon,
      has: ids.map((id) => {
        const of1 = its.filter((p) => p.id === id)
        const persona = of === 'personas' ? personas.find((p) => p.name === id) : undefined
        // Its name first: that is what the thing itself puts in.
        const one = { key: `${of}.${id}`, label: of1[0]!.name, about: persona?.description ?? '', icon, persona, put: written(of1[0]!.key) }
        return of1.length > 1 ? { ...one, has: of1.map(leaf) } : one
      }),
    }
  })
  const seen = (x: Source | Item) => x.project_id === 0 || x.project_id === project
  const items = (registry?.items ?? []).filter(seen)
  const named = (i: Item, icon: string, folder = ''): Value => ({ key: `@${i.id}`, label: i.name, about: i.description, icon, put: `@${folder}${i.name}` })
  out.push(
    { key: 'skills', label: 'Skills', about: '', icon: kindIcon.skill, has: items.filter((i) => i.kind === 'skill').map((i) => named(i, kindIcon.skill)) },
    {
      key: 'docs', label: 'Documents', about: '', icon: kindIcon.doc,
      has: [
        ...(registry?.sources ?? []).filter((s) => s.kind === 'doc' && seen(s)).map((s) => ({
          key: `folder.${s.id}`, label: s.name, about: s.description || 'Folder', icon: 'folder', put: `@${s.name}`,
          has: items.filter((i) => i.source_id === s.id).map((i) => named(i, kindIcon.doc, `${s.name}/`)),
        })),
        ...items.filter((i) => i.kind === 'doc' && !i.source_id).map((i) => named(i, kindIcon.doc)),
      ],
    },
  )
  return out.filter((v) => v.has?.length)
}

// ends are all that can be put in below some, with the way to each.
export function ends(all: Value[], way: string[] = []): { v: Value; way: string[] }[] {
  return all.flatMap((v) => [...(v.has ? ends(v.has, [...way, v.label]) : [{ v, way }]), ...(v.has && v.put?.startsWith('@') ? [{ v, way }] : [])])
}
