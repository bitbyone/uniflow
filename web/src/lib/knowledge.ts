// What the pages of skills and documents say of them.
import type { KnowledgeKind, Source } from './types'

export const kindIcon: Record<KnowledgeKind, string> = { skill: 'wand-magic-sparkles', doc: 'book' }

// sourceName is a source as a person knows it: owner/repo, and the
// directory it is limited to.
export function sourceName(s: Source): string {
  const repo = s.url.replace(/\.git$/, '').split(/[/:]/).slice(-2).join('/')
  return s.dir ? `${repo}/${s.dir}` : repo
}

// Target is who something is given to: a persona, a project's team ('' as
// the persona), or a persona in a project.
export interface Target {
  persona: string
  project_id: number
  name: string
  icon: string
}

// Thing is what is given: an item, or all of a source.
export interface Thing {
  item_id: number
  source_id: number
}

export const thingKey = (t: Thing) => (t.item_id ? `i${t.item_id}` : `s${t.source_id}`)

// Gift is something given to a target, as its chip says it.
export interface Gift {
  id: number
  persona: string
  project_id: number
  name: string
  about: string
  always?: boolean
  // How much of an MCP server it gives.
  extent?: string
}
