<script lang="ts">
  // A picture being made a face: moved and zoomed within the square that is
  // kept, with a mouse, fingers or the keyboard.
  import { untrack } from 'svelte'
  import Dialog from '#lib/ui/Dialog.svelte'
  import { value } from '#lib/dom.ts'
  import { draw, first, within, zoomed, type Cut } from './picture.ts'

  let { img, busy = false, error = null, onuse, onclose }: {
    img: HTMLImageElement
    busy?: boolean
    error?: Error | null
    onuse: (png: Blob) => void
    onclose: () => void
  } = $props()

  const most = 5 // times
  const w = untrack(() => img.naturalWidth)
  const h = untrack(() => img.naturalHeight)
  const whole = Math.min(w, h)

  let open = $state(true)
  let cut = $state<Cut>(first(w, h))
  let size = $state(1) // of the frame, on the screen
  const zoom = $derived(whole / cut.side)
  const set = (c: Cut) => (cut = within(c, w, h, whole / most))

  // Where each finger is; two of them zoom.
  const held = new Map<number, { x: number; y: number }>()
  const span = () => {
    const [a, b] = [...held.values()]
    return { x: (a.x + b.x) / 2, y: (a.y + b.y) / 2, d: Math.hypot(a.x - b.x, a.y - b.y) || 1 }
  }
  const at = (e: MouseEvent) => {
    const r = (e.currentTarget as HTMLElement).getBoundingClientRect()
    return { x: e.clientX - r.x, y: e.clientY - r.y }
  }
  const moved = (c: Cut, dx: number, dy: number): Cut => ({ ...c, x: c.x - (dx * c.side) / size, y: c.y - (dy * c.side) / size })

  function down(e: PointerEvent & { currentTarget: HTMLElement }) {
    if (held.size === 2) return
    e.currentTarget.setPointerCapture(e.pointerId)
    held.set(e.pointerId, at(e))
  }
  function move(e: PointerEvent) {
    const was = held.get(e.pointerId)
    if (!was) return
    const now = at(e)
    if (held.size === 1) {
      held.set(e.pointerId, now)
      set(moved(cut, now.x - was.x, now.y - was.y))
      return
    }
    const a = span()
    held.set(e.pointerId, now)
    const b = span()
    scale(b.d / a.d, b.x, b.y, moved(cut, b.x - a.x, b.y - a.y))
  }
  const up = (e: PointerEvent) => held.delete(e.pointerId)

  // scale zooms by a factor about a point of the frame.
  function scale(by: number, x = size / 2, y = size / 2, c = cut) {
    const side = Math.min(Math.max(c.side / by, whole / most), whole)
    set(zoomed(c, side, x / size, y / size))
  }
  // Not onwheel, which may not keep the page from scrolling.
  function wheel(node: HTMLElement) {
    const f = (e: WheelEvent) => {
      e.preventDefault()
      const r = node.getBoundingClientRect()
      scale(Math.exp(-e.deltaY / (e.ctrlKey ? 100 : 400)), e.clientX - r.x, e.clientY - r.y)
    }
    node.addEventListener('wheel', f, { passive: false })
    return () => node.removeEventListener('wheel', f)
  }
  function key(e: KeyboardEvent) {
    const step = size / 20
    const by: Record<string, () => void> = {
      ArrowLeft: () => set(moved(cut, step, 0)),
      ArrowRight: () => set(moved(cut, -step, 0)),
      ArrowUp: () => set(moved(cut, 0, step)),
      ArrowDown: () => set(moved(cut, 0, -step)),
      '+': () => scale(1.1),
      '=': () => scale(1.1),
      '-': () => scale(1 / 1.1),
    }
    if (!by[e.key]) return
    e.preventDefault()
    by[e.key]()
  }
</script>

<Dialog title="Place the picture" size="s" label="Use it" bind:open {onclose} {busy} {error} onsubmit={async () => onuse(await draw(img, cut))}>
  <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
  <div class="frame" role="group" aria-label="The picture: drag to move it, scroll or pinch to zoom; arrows, + and - do too" tabindex="0" bind:clientWidth={size}
    onpointerdown={down} onpointermove={move} onpointerup={up} onpointercancel={up} onkeydown={key} {@attach wheel}>
    <img src={img.src} alt="" draggable="false" style:width="{(w / cut.side) * 100}%" style:left="{(-cut.x / cut.side) * 100}%" style:top="{(-cut.y / cut.side) * 100}%" />
  </div>
  <!-- Numbers, as it counts with them and does not turn text into them. -->
  <wa-slider label="Zoom" min={1} max={most} step={0.01} value={Number(zoom.toFixed(2))} oninput={(e: Event) => scale(Number(value(e)) / zoom)}></wa-slider>
</Dialog>

<style>
  .frame {
    position: relative;
    width: min(100%, 18rem);
    aspect-ratio: 1;
    margin-inline: auto;
    overflow: hidden;
    /* As a face is shown. */
    border-radius: 26.5%;
    background: var(--uf-sunken);
    cursor: grab;
    touch-action: none;
  }
  .frame:active {
    cursor: grabbing;
  }
  .frame:focus-visible {
    outline: var(--wa-focus-ring);
    outline-offset: var(--wa-focus-ring-offset);
  }
  img {
    position: absolute;
    max-width: none;
    height: auto;
    pointer-events: none;
    user-select: none;
  }
</style>
