<script lang="ts">
  // A dialog: a form with its actions at the bottom, or, with no onsubmit,
  // something to read. It is there as long as it is open.
  import { onMount, type Snippet } from 'svelte'
  import { onClosed } from '#lib/dom.ts'
  import FormActions from './FormActions.svelte'

  let { title, size = 'm', open = $bindable(true), fresh = false, onclose, onsubmit, label, danger, busy, disabled, error, cancel, note = '', actions, children }: {
    title: string
    size?: 's' | 'm' | 'l' | 'xl'
    open?: boolean
    // What it makes is new: it starts in its first field. One that shows
    // what there is does not, or a phone's keyboard would cover it.
    fresh?: boolean
    onclose: () => void
    onsubmit?: () => void
    label?: string
    // Submitting it takes something away.
    danger?: boolean
    busy?: boolean
    disabled?: boolean
    error?: Error | string | null
    cancel?: string
    // A few words beside the buttons.
    note?: string
    // More buttons, beside them too.
    actions?: Snippet
    children: Snippet
  } = $props()

  let form = $state<HTMLFormElement>()

  // One opened from within another's form is not to send that one too.
  function submit(e: SubmitEvent) {
    e.preventDefault()
    e.stopPropagation()
    if (!busy && !disabled) onsubmit?.()
  }

  // The field has to be drawn first; a dialog made open sends no
  // wa-after-show.
  onMount(async () => {
    if (!fresh) return
    const field = form?.querySelector<HTMLElement & { updateComplete: Promise<unknown> }>('wa-input, wa-textarea')
    await field?.updateComplete
    requestAnimationFrame(() => field?.focus())
  })
</script>

<wa-dialog label={title} {open} onwa-after-hide={onClosed(onclose)} style="--width: var(--uf-dialog-{size})">
  {#if onsubmit}
    <form class="stack" bind:this={form} onsubmit={submit}>{@render children()}</form>
    <div slot="footer" class="stack tight">
      <FormActions {label} {danger} {busy} {disabled} {error} {cancel} oncancel={() => (open = false)} onsubmit={() => form?.requestSubmit()}>
        {#if note}<span class="quiet small">{note}</span>{/if}
        {@render actions?.()}
      </FormActions>
    </div>
  {:else}
    <div class="stack">{@render children()}</div>
  {/if}
</wa-dialog>

<style>
  [slot='footer'] {
    width: 100%;
  }
</style>
