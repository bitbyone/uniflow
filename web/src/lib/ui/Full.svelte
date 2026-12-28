<script lang="ts">
  // A field for a long text in a dialog. On a phone, writing in it takes
  // the whole screen, as much of it as the keyboard leaves.
  import { tick, type Snippet } from 'svelte'

  let { label, headed = false, hint, off = false, tools, children }: {
    label: string
    // Whether its label is above it here too: a Web Awesome field has one
    // of its own.
    headed?: boolean
    hint?: string
    // It is only read.
    off?: boolean
    // Beside the label; they are told whether it has the whole screen.
    tools?: Snippet<[boolean]>
    children: Snippet
  } = $props()

  let field = $state<HTMLElement>()
  let full = $state(false)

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
    if (off || (e.target as Element).closest('.uf-placeholder') || !matchMedia('(max-width: 700px)').matches) return
    addEventListener('mouseup', () => (full ||= !!field?.contains(document.activeElement)), { once: true })
  }
  async function done() {
    if (field?.contains(document.activeElement)) (document.activeElement as HTMLElement).blur()
    full = false
    await tick()
    field?.scrollIntoView({ block: 'nearest' })
  }
</script>

<div class={['field', { full }]} data-field data-full={full || undefined} bind:this={field}>
  {#if headed || full}
    <div class="row tight">
      <span class="label grow cut">{label}</span>
      {@render tools?.(full)}
      {#if full}<wa-button size="s" variant="brand" onclick={done}>Done</wa-button>{/if}
    </div>
  {/if}
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="what" onmousedown={write}>{@render children()}</div>
  {#if hint}<span class="quiet hint">{hint}</span>{/if}
</div>

<style>
  .field {
    display: grid;
    gap: var(--wa-space-2xs);
    align-content: start;
    min-width: 0;
  }
  .what {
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
    padding: calc(var(--wa-space-xs) + env(safe-area-inset-top)) 0 0;
    background: var(--uf-card);
    /* Under the keyboard too, as it comes and goes. */
    box-shadow: 0 100vh 0 var(--uf-card);

    > .row {
      flex-wrap: nowrap;
      padding-inline: var(--wa-space-s);
    }
    > .what {
      grid-template-rows: minmax(0, 1fr);
      border-block-start: 1px solid var(--uf-line);
    }
    > .hint {
      display: none;
    }
    :global(wa-textarea) {
      display: flex;
      flex-direction: column;
      min-height: 0;
    }
    /* The one above says it; this one still names the field. */
    :global(wa-textarea::part(label)) {
      position: absolute;
      clip-path: inset(50%);
    }
    :global(wa-textarea::part(hint)),
    :global(wa-textarea::part(textarea-adjuster)) {
      display: none;
    }
    /* It has set its height itself. */
    :global(wa-textarea::part(base)) {
      flex: 1;
      min-height: 0;
      height: auto !important;
      border: 0;
      border-radius: 0;
      box-shadow: none;
      outline: none;
    }
    :global(wa-textarea::part(textarea)) {
      height: 100% !important;
      max-height: none;
      padding-inline: var(--wa-space-s);
      border: 0;
      border-radius: 0;
      box-shadow: none;
      outline: none;
      resize: none;
    }
  }
</style>
