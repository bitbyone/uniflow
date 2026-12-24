<script lang="ts">
  // What a source's update changes in its skills, and taking it.
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { onClosed } from '#lib/dom.ts'
  import { sourceName } from '#lib/knowledge.ts'
  import { q } from '#lib/queries.ts'
  import type { Source } from '#lib/types.ts'

  let { source, onclose }: { source: Source; onclose: () => void } = $props()

  let open = $state(true)
  const changes = createQuery(() => ({ ...q.sourceChanges(source.id), enabled: !!source.update }))
  const variant = { added: 'success', changed: 'brand', removed: 'danger' }
  const line = (l: string) => (l.startsWith('+') ? 'add' : l.startsWith('-') ? 'del' : '')

  const take = createMutation(() => ({
    mutationFn: () => api.updateSource(source.id, source.update),
    onSuccess: () => (open = false),
  }))
</script>

<wa-dialog label="Update {sourceName(source)}" {open} onwa-after-hide={onClosed(onclose)} style="--width: 64rem">
  <p class="quiet"><code>{source.commit.slice(0, 7)}</code> <wa-icon name="arrow-right"></wa-icon> <code>{source.update.slice(0, 7)}</code></p>
  {#if changes.isPending}<wa-spinner></wa-spinner>{/if}
  {#each changes.data ?? [] as c (c.path)}
    <wa-details open={c.how === 'changed'}>
      <span slot="summary"><wa-badge variant={variant[c.how]} appearance="outlined">{c.how}</wa-badge> <b>{c.name}</b></span>
      {#each c.files ?? [] as f (f.path)}
        <div class="file"><code>{f.path}</code> <span class="quiet">{f.how}</span></div>
        {#if f.diff?.length}
          <pre>{#each f.diff as l, i (i)}<span class={line(l)}>{l || ' '}</span>{/each}</pre>
        {/if}
      {/each}
    </wa-details>
  {/each}
  {#if changes.error ?? take.error}<wa-callout variant="danger" size="s">{(changes.error ?? take.error)?.message}</wa-callout>{/if}
  <div slot="footer" class="row">
    <span class="quiet grow">New runs use it; running ones keep what they got.</span>
    <wa-button onclick={() => (open = false)}>Not now</wa-button>
    <wa-button variant="brand" loading={take.isPending} disabled={!changes.data || !source.update} onclick={() => take.mutate()}>Update</wa-button>
  </div>
</wa-dialog>

<style>
  p {
    margin-top: 0;
  }
  wa-details {
    margin-bottom: var(--wa-space-xs);
  }
  .file {
    margin-top: var(--wa-space-xs);
  }
  .row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-xs);
    width: 100%;
  }
  .grow {
    flex: 1;
  }
  pre {
    margin: var(--wa-space-2xs) 0 0;
    padding: var(--wa-space-xs) 0;
    max-height: 24rem;
    overflow: auto;
    font-size: var(--wa-font-size-xs);
  }
  pre span {
    display: block;
    padding: 0 var(--wa-space-s);
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }
  .add {
    background: var(--wa-color-success-fill-quiet);
    color: var(--wa-color-success-on-quiet);
  }
  .del {
    background: var(--wa-color-danger-fill-quiet);
    color: var(--wa-color-danger-on-quiet);
  }
</style>
