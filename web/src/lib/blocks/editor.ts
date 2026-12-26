// What the rows of the block editor reach of it.
import type { Blocks, Container, Names } from './blocks.ts'
import type { BlockNode, Level } from '#lib/types.ts'

export type Act = 'edit' | 'show' | 'off' | 'on' | 'replace' | 'original' | 'up' | 'down' | 'apart' | 'library' | 'remove' | 'add-into'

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
  grab: (e: PointerEvent, id: number, from: Container) => void
  key: (e: KeyboardEvent, id: number, from: Container, index: number) => void
}
