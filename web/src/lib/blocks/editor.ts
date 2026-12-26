// What the rows of the block editor reach of it.
import type { Blocks, Container, Names } from './blocks.ts'
import type { BlockAgent, BlockNode, Level, MissingLink } from '#lib/types.ts'

export type Act = 'edit' | 'show' | 'off' | 'on' | 'replace' | 'original' | 'up' | 'down' | 'apart' | 'library' | 'remove' | 'add-into'

export const actIcon: Record<Act, string> = {
  edit: 'pen', show: 'eye', off: 'eye-slash', on: 'eye', replace: 'right-left', original: 'arrow-rotate-left', up: 'arrow-up', down: 'arrow-down',
  apart: 'object-ungroup', library: 'cube', remove: 'trash', 'add-into': 'plus',
}

export interface EditorCtx {
  bs: Blocks
  own: Level
  names: Names
  levelOf: (l: Level) => string
  // The block whose part of the prompt is shown, 0 for none.
  hit: number
  opened: Set<number>
  // The blocks picked to make a group of, null when none are picked.
  selection: number[] | null
  toggle: (id: number) => void
  select: (id: number) => void
  act: (a: Act, node: BlockNode, container: Container, index: number) => void
  // What the blocks lead to that the persona here does not get, and, at
  // the other levels, the agents that lack something of a block.
  links: MissingLink[]
  lacking: (id: number) => BlockAgent[]
  // Adds what a link leads to, its folder or only the document, to this
  // level's list or to a group; mayHold says whether a group can take it.
  fix: (l: MissingLink, to: Container, whole: boolean) => void
  mayHold: (l: MissingLink, group: number) => boolean
  grab: (e: PointerEvent, id: number, from: Container) => void
  key: (e: KeyboardEvent, id: number, from: Container, index: number) => void
}
