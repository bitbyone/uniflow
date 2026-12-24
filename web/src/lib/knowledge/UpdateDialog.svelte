<script lang="ts">
  // What a source's update changes in its skills, and taking it.
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { sourceName } from '#lib/knowledge.ts'
  import { q } from '#lib/queries.ts'
  import Dialog from '#lib/ui/Dialog.svelte'
  import State from '#lib/ui/State.svelte'
  import type { Source } from '#lib/types.ts'

  let { source, onclose }: { source: Source; onclose: () => void } = $props()

  let open = $state(true)
  const changes = createQuery(() => ({ ...q.sourceChanges(source.id), enabled: !!source.update }))
  const tone = { added: 'done', changed: 'active', removed: 'failed' } as const
  const line = (l: string) => (l.startsWith('+') ? 'add' : l.startsWith('-') ? 'del' : '')

  const take = createMutation(() => ({
    mutationFn: () => api.updateSource(source.id, source.update),
    onSuccess: () => (open = false),
  }))
</script>

<Dialog title="Update {sourceName(source)}" size="xl" bind:open {onclose} onsubmit={() => take.mutate()} label="Update" cancel="Not now"
  busy={take.isPending} disabled={!changes.data || !source.update} error={changes.error ?? take.error} note="New runs use it; running ones keep what they got.">
  <p class="quiet"><code>{source.commit.slice(0, 7)}</code> <wa-icon name="arrow-right"></wa-icon> <code>{source.update.slice(0, 7)}</code></p>
  {#if changes.isPending}<wa-spinner></wa-spinner>{/if}
  {#each changes.data ?? [] as c (c.path)}
    <wa-details open={c.how === 'changed'}>
      <span slot="summary"><State tone={tone[c.how]} label={c.how} /> <b>{c.name}</b></span>
      <div class="stack tight">
        {#each c.files ?? [] as f (f.path)}
          <div><code>{f.path}</code> <span class="quiet small">{f.how}</span></div>
          {#if f.diff?.length}
            <pre>{#each f.diff as l, i (i)}<span class={line(l)}>{l || ' '}</span>{/each}</pre>
          {/if}
        {/each}
      </div>
    </wa-details>
  {/each}
</Dialog>

<style>
  pre {
    max-height: 24rem;
    padding-inline: 0;
  }
  pre span {
    display: block;
    padding: 0 var(--wa-space-s);
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }
  .add {
    background: var(--uf-done-fill);
    color: var(--uf-done-text);
  }
  .del {
    background: var(--uf-failed-fill);
    color: var(--uf-failed-text);
  }
</style>
