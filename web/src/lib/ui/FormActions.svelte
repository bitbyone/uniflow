<script lang="ts">
  // The end of a form: what went wrong, then Cancel and the button that
  // submits it. More buttons go to the left, and saved says it is done.
  import type { Snippet } from 'svelte'
  import ErrorNote from './ErrorNote.svelte'

  let { label = 'Save', busy = false, saved = false, disabled = false, error, onsubmit, oncancel, cancel = 'Cancel', children }: {
    label?: string
    busy?: boolean
    saved?: boolean
    disabled?: boolean
    error?: Error | string | null
    // When the button is not in the form it submits.
    onsubmit?: () => void
    oncancel?: () => void
    cancel?: string
    children?: Snippet
  } = $props()
</script>

<ErrorNote {error} />
<div class="row tight">
  {@render children?.()}
  <span class="grow"></span>
  {#if saved}<span class="small ok"><wa-icon name="circle-check"></wa-icon> Saved</span>{/if}
  {#if oncancel}<wa-button onclick={oncancel}>{cancel}</wa-button>{/if}
  <wa-button variant="brand" type={onsubmit ? 'button' : 'submit'} onclick={onsubmit} loading={busy} {disabled}>{label}</wa-button>
</div>
