// Giving things to a persona from its map: only here, to the whole team,
// or in every project.
import { api } from '#lib/api.ts'
import type { KnowledgeKind } from '#lib/types.ts'
import type { Scope } from './map.ts'

// Giving is a thing about to be given.
export interface Giving {
  what: 'item' | 'source' | 'server'
  id: number
  name: string
  kind?: KnowledgeKind
  // Only its project sees it, so it cannot be given in every project.
  own: boolean
}

export const target = (scope: Scope, persona: string, project: number) =>
  ({ persona: scope === 'team' ? '' : persona, project_id: scope === 'everywhere' ? 0 : project })

export function give(g: Giving, scope: Scope, persona: string, project: number, always: boolean, tools: string[] | null): Promise<unknown> {
  const to = target(scope, persona, project)
  if (g.what === 'server') return api.assignMCP({ server_id: g.id, ...to, tools })
  return api.assign({ item_id: g.what === 'item' ? g.id : 0, source_id: g.what === 'source' ? g.id : 0, ...to, always })
}
