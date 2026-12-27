// Placeholders in a text, {{personas.chief.name}}, as the server fills
// them in at a run (core/blocks/placeholders.go).
import type { Placeholder, PlaceholderOf } from '#lib/types.ts'

const pattern = /(?<!\$)\{\{\s*((?:me|project|personas|projects|mcp)\.[\p{L}\p{N}_.-]+)\s*\}\}/gu

export interface Placed {
  key: string
  from: number
  to: number
}

export const placed = (text: string): Placed[] =>
  [...text.matchAll(pattern)].map((m) => ({ key: m[1]!, from: m.index, to: m.index + m[0].length }))

export const written = (key: string) => `{{${key}}}`

// whose says of what one is that depends on who gets the text.
export const whose: Partial<Record<PlaceholderOf, string>> = { me: 'The agent itself', project: 'Its project or room' }

// meaning is what one stands for, in words.
export const meaning = (p: Placeholder | undefined) =>
  !p ? 'Stands for nothing there is' : p.known ? p.value || 'Empty now' : 'Depends on who gets the text'
