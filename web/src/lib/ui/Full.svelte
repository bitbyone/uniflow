<script lang="ts">
  // The frame of the editor of a long text. On a phone or a tablet,
  // writing in it takes the whole screen, as much of it as the keyboard
  // leaves. Plain fields
  // have the composer for that.
  import { tick, type Snippet } from 'svelte'
  import { awaitKeyboard } from '#lib/keyboard.ts'
  import { keepFocus, onTouch } from './compose.svelte.ts'
  import { morph } from './morph.ts'

  let { label, hint, off = false, tools, foot, onsettled, children }: {
    label: string
    hint?: string
    // It is only read.
    off?: boolean
    // Beside the label.
    tools?: Snippet
    // In the frame, under the text, while it has the whole screen.
    foot?: Snippet
    // It has stopped moving.
    onsettled?: () => void
    children: Snippet
  } = $props()

  let field = $state<HTMLElement>()
  let full = $state(false)
  let what = $state<HTMLElement>()

  // Going back leaves the whole screen, not the dialog.
  $effect(() => {
    if (!full) return
    const around = field?.closest('wa-dialog')
    const back = (e: Event) => {
      if (e.target !== around) return
      e.preventDefault()
      done()
    }
    around?.addEventListener('wa-hide', back)
    return () => around?.removeEventListener('wa-hide', back)
  })

  // Once the finger is up, wherever the page has scrolled to by then. A
  // badge has taps of its own.
  function write(e: MouseEvent) {
    if (off || (e.target as Element).closest('.uf-placeholder') || !onTouch()) return
    addEventListener('mouseup', () => {
      if (full || !field?.contains(document.activeElement)) return
      awaitKeyboard()
      void to(true)
    }, { once: true })
  }
  // It zooms out of its place in the dialog, and back.
  async function to(whole: boolean) {
    const was = what!.getBoundingClientRect()
    full = whole
    await tick()
    if (!whole) field?.scrollIntoView({ block: 'nearest' })
    await morph(what!, was)
    onsettled?.()
  }
  function done() {
    if (field?.contains(document.activeElement)) (document.activeElement as HTMLElement).blur()
    void to(false)
  }
</script>

<div class={['field', { full }]} data-field data-full={full || undefined} bind:this={field}>
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="row tight" onmousedown={full ? keepFocus : undefined}>
    <span class="label grow cut">{label}</span>
    {@render tools?.()}
  </div>
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class={['what', { frame: full }]} bind:this={what} onmousedown={write}>
    {@render children()}
    {#if full}
      <!-- svelte-ignore a11y_no_static_element_interactions -->
      <div class="foot" onmousedown={keepFocus}>
        {@render foot?.()}
        <wa-button class="done" variant="brand" pill onclick={done}><wa-icon name="check" label="Done"></wa-icon></wa-button>
      </div>
    {/if}
  </div>
  {#if hint}<span class="quiet hint">{hint}</span>{/if}
</div>

<style>
  .field {
    display: grid;
    gap: var(--wa-space-2xs);
    align-content: start;
    min-width: 0;
  }
  .what:not(.frame) {
    display: grid;
    min-width: 0;
  }
  .label {
    font-size: var(--wa-font-size-s);
    font-weight: var(--wa-form-control-label-font-weight);
  }
  .hint {
    font-size: var(--wa-font-size-xs);
  }
  .full {
    position: fixed;
    inset: var(--uf-seen-top, 0) 0 auto;
    z-index: 1;
    height: var(--uf-seen, 100dvh);
    grid-template-rows: auto minmax(0, 1fr);
    align-content: stretch;
    padding: calc(var(--wa-space-s) + env(safe-area-inset-top)) var(--wa-space-s) var(--wa-space-s);
    background: var(--uf-card);

    > .row {
      flex-wrap: nowrap;
    }
    > .hint {
      display: none;
    }
    /* Under the keyboard too, as it comes and goes. */
    &::after {
      content: '';
      position: absolute;
      inset: 100% 0 auto;
      height: 100vh;
      background: inherit;
    }
  }
  :global(:root:not([data-keyboard])) .full {
    padding-bottom: calc(var(--wa-space-s) + env(safe-area-inset-bottom));
  }
  /* A tablet has room around it. */
  @media (min-width: 701px) {
    .full {
      gap: var(--uf-space-sm);
      padding-inline: max(var(--wa-space-xl), calc((100% - var(--uf-form-max)) / 2));
      padding-top: calc(var(--wa-space-l) + env(safe-area-inset-top));
    }
  }
</style>
