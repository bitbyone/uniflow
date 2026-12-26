// What the pages of skills and documents say of them.
import type { KnowledgeKind, Source } from './types'

export const kindIcon: Record<KnowledgeKind, string> = { skill: 'wand-magic-sparkles', doc: 'book' }

// sourceName is a source as a person knows it: owner/repo, and the
// directory it is limited to.
export function sourceName(s: Source): string {
  const repo = s.url.replace(/\.git$/, '').split(/[/:]/).slice(-2).join('/')
  return s.dir ? `${repo}/${s.dir}` : repo
}
