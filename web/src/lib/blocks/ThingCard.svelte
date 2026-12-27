<script lang="ts">
  // A thing on the Blocks page with, once opened, what is in it: a folder's
  // documents, a repository's skills, or a group's blocks, to change there.
  import type { Block } from '#lib/types.ts'
  import ErrorNote from '#lib/ui/ErrorNote.svelte'
  import BlockRow from './BlockRow.svelte'
  import { kindIcon, kindName } from './blocks.ts'
  import { what, type Thing } from './things.ts'
  import ThingRow, { type PageCtx } from './ThingRow.svelte'

  let { t, ctx, onedit, onmove, onfill }: {
    t: Thing
    ctx: PageCtx
    // A text or a group that is only in this one.
    onedit: (b: Block) => void
    onmove: (act: 'up' | 'down' | 'out', id: number, index: number) => void
    // Adding to the group.
    onfill: () => void
  } = $props()

  const mine = $derived(ctx.uses.mine(t))
  const open = $derived(ctx.opened.has(t.key))
  const inside = $derived(ctx.all.filter((x) => x.item && x.item.source_id === t.source?.id))
  const ids = $derived(t.block.blocks ?? [])
  const thingOf = (b: Block) => ctx.all.find((x) => x.block.id === b.id || (b.item_id > 0 && x.item?.id === b.item_id) || (b.source_id > 0 && x.source?.id === b.source_id) || (b.server_id > 0 && x.server?.id === b.server_id))
  function show(b: Block, k?: Thing) {
    if (k && !k.source) ctx.open(k)
    else if (b.kind === 'text' || b.kind === 'group') onedit(b)
  }
  const moves = (i: number) => [
    ...(i > 0 ? [{ value: 'up', label: 'Move up', icon: 'arrow-up' }] : []),
    ...(i < ids.length - 1 ? [{ value: 'down', label: 'Move down', icon: 'arrow-down' }] : []),
    { value: 'out', label: `Take out of ${t.name}`, icon: 'trash', danger: true },
  ]
</script>

<div class={['block', { inherited: !mine, holds: open }]}>
  <ThingRow {t} {ctx} />
  {#if t.source?.error}<div class="more"><ErrorNote error="The last check failed, runs get what was read before: {t.source.error}" /></div>{/if}
  {#if t.server?.error && !ctx.uses.signsIn(t)}<div class="more"><ErrorNote error="The last check failed: {t.server.error}" /></div>{/if}
  {#if open}
    <div class="kids">
      {#if t.source}
        {#each inside as i (i.key)}<ThingRow t={i} inside {ctx} />{:else}<p class="quiet small">Nothing was found in it.</p>{/each}
        {#if t.source.skipped?.length}
          <wa-details appearance="plain" class="small" summary="{t.source.skipped.length} left out">
            {#each t.source.skipped as line (line)}<div class="quiet">{line}</div>{/each}
          </wa-details>
        {/if}
      {:else}
        {#each ids as id, i (id)}
          {@const b = ctx.uses.bs.block(id)}
          {@const k = b && thingOf(b)}
          {#if b}
            <BlockRow icon={k?.icon ?? kindIcon[b.kind]} name={b.name || kindName[b.kind]} about={k ? `${what(k)}${k.about ? ` · ${k.about}` : ''}` : `${kindName[b.kind]} · only in this group`}
              onopen={() => show(b, k)} acts={mine ? moves(i) : []} onact={(a) => onmove(a as 'up' | 'down' | 'out', id, i)} />
          {/if}
        {:else}
          <p class="quiet small">Empty.</p>
        {/each}
        {#if mine}
          <div class="fill"><wa-button size="s" onclick={onfill}><wa-icon slot="start" name="plus"></wa-icon> Add to {t.name}</wa-button></div>
        {/if}
      {/if}
    </div>
  {/if}
</div>

<style>
  .block {
    min-width: 0;
    background: var(--uf-block);
    border-radius: var(--uf-radius-card);
    box-shadow: var(--uf-shadow-card);
  }
  .inherited {
    background: var(--uf-block-inherited);
    box-shadow: 0 0 0 1px var(--uf-line);
  }
  .holds {
    background: var(--uf-block-open);
  }
  .kids {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: var(--wa-space-xs);
    padding: 0 var(--uf-space-sm) var(--uf-space-sm);
  }
  .kids > :global(.row) {
    background: var(--uf-block-step);
    border-radius: var(--uf-radius-control);
  }
  .more {
    padding: 0 var(--uf-space-sm) var(--uf-space-sm);
  }
  @media (max-width: 700px) {
    .fill {
      text-align: end;
    }
  }
</style>
