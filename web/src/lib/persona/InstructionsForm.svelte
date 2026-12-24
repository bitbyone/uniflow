<script lang="ts">
  // Instructions being written; they are the person's until saved, whatever
  // is refetched.
  import { createMutation } from '@tanstack/svelte-query'
  import { untrack } from 'svelte'
  import { value } from '#lib/dom.ts'
  import { about } from '#lib/format.ts'

  let { was, note, hint, required = false, save }: {
    was: string
    note: string
    hint: string
    required?: boolean
    save: (text: string) => Promise<unknown>
  } = $props()

  let text = $state(untrack(() => was))
  const bytes = $derived(new TextEncoder().encode(text).length)
  const keep = createMutation(() => ({ mutationFn: () => save(text) }))
  const changed = $derived(text.trim() !== was.trim())
</script>

<form onsubmit={(e) => { e.preventDefault(); keep.mutate() }}>
  <p>{note}</p>
  <wa-textarea class="code" size="s" label="Text" {hint} {required} rows="18" value={text} oninput={(e: Event) => (text = value(e))}></wa-textarea>
  {#if keep.error}<wa-callout variant="danger" size="s">{keep.error.message}</wa-callout>{/if}
  <div class="row">
    <span class="quiet">{about(Math.ceil(bytes / 4))} tokens</span>
    <wa-button size="s" variant="brand" type="submit" disabled={!changed} loading={keep.isPending}>Save</wa-button>
  </div>
</form>

<style>
  form {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-s);
  }
  p {
    margin: var(--wa-space-2xs) 0 0;
    font-size: var(--wa-font-size-s);
  }
  .row {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }
  .code::part(textarea) {
    font-family: var(--wa-font-family-code);
    font-size: var(--wa-font-size-s);
  }
</style>
