<script lang="ts">
  // The end of a form: what went wrong, then Cancel and the button that
  // submits it. More buttons go to the left, and saved says it is done.
  import type { Snippet } from 'svelte'
  import ErrorNote from './ErrorNote.svelte'

  let { label = 'Save', danger = false, busy = false, saved = false, disabled = false, error, onsubmit, oncancel, cancel = 'Cancel', children }: {
    label?: string
    danger?: boolean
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
<div class="row tight end">
  <div class="row tight extra">{@render children?.()}</div>
  {#if saved}<span class="small ok"><wa-icon name="circle-check"></wa-icon> Saved</span>{/if}
  {#if oncancel}<wa-button onclick={oncancel}>{cancel}</wa-button>{/if}
  <wa-button variant={danger ? 'danger' : 'brand'} type={onsubmit ? 'button' : 'submit'} onclick={onsubmit} loading={busy} {disabled}>{label}</wa-button>
</div>

<style>
  .end {
    justify-content: flex-end;
  }
  .extra {
    flex: 1;
  }
  /* A phone: the buttons stay together, under the rest. */
  @media (max-width: 700px) {
    .extra {
      flex-basis: 100%;
    }
    .extra:not(:has(*)) {
      display: none;
    }
  }
</style>
