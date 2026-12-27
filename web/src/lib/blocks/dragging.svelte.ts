// Moving blocks of the editor: dragged by the grip, by mouse, finger or
// pencil, one step by the arrow keys, or a new one from beside the lists.
import type { Block, BlockChange } from '#lib/types.ts'
import { kindName, type Blocks, type Container } from './blocks.ts'

export interface Target {
  c: Container
  at: number
  // Into the group itself, not before or after a block.
  into: boolean
  rect: DOMRect
  before: boolean
}

interface Held {
  id: number
  // Where it is taken from; one from beside the lists is in none yet.
  from: Container | null
  block?: Block
  name: string
}

export class Dragging {
  now = $state.raw<(Held & { x: number; y: number; moved: boolean; to?: Target }) | null>(null)

  constructor(
    private readonly bs: () => Blocks,
    private readonly apply: (c: BlockChange | string) => void,
    private readonly show: (group: number) => void,
  ) {}

  grab = (e: PointerEvent, id: number, from: Container) => {
    const b = this.bs().block(id)
    this.#pull(e, { id, from, name: b?.name || kindName[b?.kind ?? 'text'] })
  }
  grabNew = (e: PointerEvent, block: Block, name: string) => this.#pull(e, { id: block.id, from: null, block: $state.snapshot(block) as Block, name })

  key = (e: KeyboardEvent, id: number, from: Container, index: number) => {
    if (e.key !== 'ArrowUp' && e.key !== 'ArrowDown') return
    e.preventDefault()
    const at = e.key === 'ArrowUp' ? index - 1 : index + 2
    if (at < 0 || at > this.bs().items(from).length) return
    const target = e.currentTarget as HTMLElement
    this.apply(this.bs().move(id, from, from, at))
    // The grip keeps the focus where the block went.
    setTimeout(() => target.closest('[data-container]')?.parentElement?.querySelector<HTMLElement>('.grip')?.focus(), 300)
  }

  #pull(e: PointerEvent, what: Held) {
    if (e.button) return
    e.preventDefault()
    this.now = { ...what, x: e.clientX, y: e.clientY, moved: false }
    const move = (m: PointerEvent) => {
      const d = this.now
      if (!d || (!d.moved && Math.hypot(m.clientX - d.x, m.clientY - d.y) < 5)) return
      this.now = { ...d, moved: true, x: m.clientX, y: m.clientY, to: this.#aim(d, m.clientX, m.clientY) }
    }
    const up = () => {
      removeEventListener('pointermove', move)
      removeEventListener('pointerup', up)
      removeEventListener('pointercancel', up)
      const d = this.now
      this.now = null
      if (d?.moved && d.to) this.#drop(d, d.to)
    }
    addEventListener('pointermove', move)
    addEventListener('pointerup', up)
    addEventListener('pointercancel', up)
  }

  #drop(d: Held, to: Target) {
    if (to.into) this.show(to.c as number)
    this.apply(d.from === null ? this.bs().insert(to.c, d.block!, to.at) : this.bs().move(d.id, d.from, to.c, to.at))
  }

  // What is under a point, by what the rows say of themselves (Row.svelte).
  #aim(d: Held, x: number, y: number): Target | undefined {
    const under = document.elementFromPoint(x, y)
    const el = under?.closest<HTMLElement>('[data-drop]')
    if (!el) {
      // Anywhere over the lists, one from beside goes to the end of the own.
      const end = d.from === null && under?.closest('.levels') ? document.querySelector<HTMLElement>('[data-own]') : null
      return end ? { c: 'list', at: this.bs().list().length, into: false, rect: end.getBoundingClientRect(), before: false } : undefined
    }
    const rect = el.getBoundingClientRect()
    const f = (y - rect.top) / rect.height
    const group = Number(el.dataset.group)
    if (group && group !== d.id && f > 0.28 && f < 0.72) return { c: group, at: this.bs().items(group).length, into: true, rect, before: false }
    const c: Container = el.dataset.container === 'list' ? 'list' : Number(el.dataset.container)
    const i = Number(el.dataset.index)
    const before = f < 0.5 || el.classList.contains('add') || el.classList.contains('drop')
    return { c, at: before ? i : i + 1, into: false, rect, before }
  }
}
