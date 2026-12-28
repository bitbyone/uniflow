<script lang="ts">
  // One of uniflow's texts being changed, or taken back to what uniflow
  // brings.
  import { createMutation } from '@tanstack/svelte-query'
  import { untrack } from 'svelte'
  import { api } from '#lib/api.ts'
  import { value } from '#lib/dom.ts'
  import type { AgentText } from '#lib/types.ts'
  import Dialog from '#lib/ui/Dialog.svelte'
  import Full from '#lib/ui/Full.svelte'

  let { text, onclose }: { text: AgentText; onclose: () => void } = $props()

  let open = $state(true)
  let written = $state(untrack(() => text.text))
  const save = createMutation(() => ({ mutationFn: () => api.saveText(text.key, written), onSuccess: () => (open = false) }))
</script>

<Dialog title={text.title} size="xl" bind:open {onclose} onsubmit={() => save.mutate()} busy={save.isPending} disabled={written.trim() === text.text}
  error={save.error} note="New runs use it.">
  {#snippet actions()}
    <wa-button appearance="plain" disabled={written.trim() === text.default} onclick={() => (written = text.default)}>Back to uniflow's</wa-button>
  {/snippet}
  <p class="quiet small">{text.about}</p>
  <Full label="Text">
    <wa-textarea class="code" label="Text" hint="A Go text/template." rows="14" value={written} oninput={(e: Event) => (written = value(e))}></wa-textarea>
  </Full>
  {#if text.fields?.length}
    <dl class="facts small">
      {#each text.fields as f (f.name)}<dt><code>{`{{.${f.name}}}`}</code></dt><dd>{f.about}{#if f.required}<span class="quiet">, needed</span>{/if}</dd>{/each}
    </dl>
  {/if}
</Dialog>
