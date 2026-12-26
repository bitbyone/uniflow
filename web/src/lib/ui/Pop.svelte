<script lang="ts">
  // A word or a picture that tells more in a bubble: under the mouse, and
  // where it is tapped or clicked, which keeps it open.
  import type { Snippet } from 'svelte'

  let { label, trigger, children }: {
    // What it is about, for who does not see it.
    label: string
    trigger: Snippet
    children: Snippet
  } = $props()

  const id = $props.id()
  let button = $state<HTMLButtonElement>()
  let panel = $state<HTMLDivElement>()
  let open = $state(false)
  // Opened by the mouse passing over, and so closed as it leaves.
  let passing = false
  let timer: ReturnType<typeof setTimeout> | undefined
  $effect(() => () => clearTimeout(timer))

  function later(e: PointerEvent, ms: number, then: () => void) {
    if (e.pointerType !== 'mouse') return
    clearTimeout(timer)
    timer = setTimeout(then, ms)
  }
  const over = (e: PointerEvent) => later(e, 150, () => {
    if (open) return
    passing = true
    panel?.showPopover()
  })
  const out = (e: PointerEvent) => later(e, 200, () => passing && panel?.hidePopover())

  // Under its trigger, above it where there is no room, and within the window.
  function place() {
    if (!button || !panel) return
    const at = button.getBoundingClientRect()
    const { width, height } = panel.getBoundingClientRect()
    const edge = 10
    const below = at.bottom + 6
    const top = below + height > innerHeight - edge && at.top - 6 - height > edge ? at.top - 6 - height : below
    panel.style.left = `${Math.max(edge, Math.min(at.left - edge, innerWidth - width - edge))}px`
    panel.style.top = `${top}px`
  }
  function toggled(e: ToggleEvent) {
    open = e.newState === 'open'
    if (open) place()
    else passing = false
  }
</script>

<svelte:window onscrollcapture={(e) => open && !(e.target instanceof Node && panel?.contains(e.target)) && panel?.hidePopover()} />

<button type="button" bind:this={button} popovertarget={id} aria-label={label} aria-expanded={open} onpointerenter={over} onpointerleave={out}
  onclick={(e) => {
    clearTimeout(timer)
    if (!open || !passing) return
    e.preventDefault()
    passing = false
  }}>{@render trigger()}</button>
<!-- svelte-ignore a11y_no_static_element_interactions -->
<div {id} popover="auto" class={['pop', { open }]} bind:this={panel} ontoggle={toggled} onpointerenter={() => clearTimeout(timer)} onpointerleave={out}>
  {@render children()}
</div>

<style>
  button {
    position: relative;
    display: inline-flex;
    align-items: center;
    width: auto;
    height: auto;
    min-height: 0;
    margin: 0;
    padding: 0;
    border: none;
    border-radius: var(--uf-radius-chip);
    background: none;
    color: inherit;
    font: inherit;
    line-height: inherit;
    cursor: pointer;
  }
  .pop {
    position: fixed;
    inset: auto;
    width: max-content;
    max-width: min(20rem, calc(100vw - 2 * var(--wa-space-s)));
    max-height: 60dvh;
    margin: 0;
    padding: var(--wa-space-s) var(--uf-card-pad);
    overflow-y: auto;
    border: none;
    border-radius: var(--uf-radius-tray);
    background: var(--uf-card);
    box-shadow: var(--uf-shadow-pop);
    color: var(--wa-color-text-normal);
    font-size: var(--wa-font-size-xs);
    /* Until it has its place. */
    opacity: 0;
  }
  .pop.open {
    opacity: 1;
  }
  @media (max-width: 700px) {
    /* Room for a finger around what is small. */
    button::after {
      content: '';
      position: absolute;
      inset: calc(-1 * var(--wa-space-s)) calc(-1 * var(--wa-space-2xs));
    }
  }
</style>
