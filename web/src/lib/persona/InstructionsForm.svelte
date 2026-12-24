<script lang="ts">
  // Instructions being written; they are the person's until saved, whatever
  // is refetched.
  import { createMutation } from '@tanstack/svelte-query'
  import { untrack } from 'svelte'
  import { value } from '#lib/dom.ts'
  import { about } from '#lib/format.ts'
  import FormActions from '#lib/ui/FormActions.svelte'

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

<form class="stack tight" onsubmit={(e) => { e.preventDefault(); keep.mutate() }}>
  <p class="small">{note}</p>
  <wa-textarea class="code" size="s" label="Text" {hint} {required} rows="18" value={text} oninput={(e: Event) => (text = value(e))}></wa-textarea>
  <FormActions busy={keep.isPending} disabled={!changed} error={keep.error}>
    <span class="quiet small">{about(Math.ceil(bytes / 4))} tokens</span>
  </FormActions>
</form>
