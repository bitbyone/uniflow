<script lang="ts">
  // The blocks there are to choose from, found by a few letters: beside
  // the lists, to be dragged into them, or in a dialog on a phone.
  import { createQuery } from '@tanstack/svelte-query'
  import { value } from '#lib/dom.ts'
  import { q } from '#lib/queries.ts'
  import type { Block, BlockKind } from '#lib/types.ts'
  import type { Blocks, Container } from './blocks.ts'
  import KindChips from './KindChips.svelte'
  import { found, things, what, type Thing } from './things.ts'

  let { bs, container = 'list', has, projectName, onpick, onwrite, ongrab }: {
    bs: Blocks
    container?: Container
    // Where the thing is had from already, '' when it is not.
    has: (t: Thing) => string
    projectName: string
    // The block, or a new one that gives the thing, its id below 0.
    onpick: (b: Block) => void
    onwrite: (kind: 'text' | 'group') => void
    ongrab?: (e: PointerEvent, b: Block, name: string) => void
  } = $props()

  const registry = createQuery(() => q.knowledge())
  const servers = createQuery(() => q.mcp())
  let search = $state('')
  let kind = $state<BlockKind | ''>('')

  // Not the group itself, nor one that holds it; and nothing of a project
  // in a group of the company.
  const fits = (t: Thing) => {
    if (container === 'list') return true
    const g = bs.block(container)
    return (t.project_id === 0 || t.project_id === g?.project_id) && t.block.id !== container && !(t.block.id > 0 && bs.holds(t.block.id, container))
  }
  const all = $derived(things(bs, registry.data, servers.data?.servers).filter(fits).map((t) => ({ t, had: has(t) })))
  const shown = $derived.by(() => {
    const had = new Map(all.map((x) => [x.t.key, x.had]))
    const out = found(all.map((x) => x.t), search, kind).map((f) => ({ ...f, had: had.get(f.thing.key) ?? '' }))
    // What is had already comes last, unless it was searched for.
    return search.trim() ? out : out.sort((a, b) => Number(!!a.had) - Number(!!b.had))
  })
  const grab = (e: PointerEvent, t: Thing) => {
    // A finger scrolls the list; it adds by the button.
    if (ongrab && e.pointerType !== 'touch' && !(e.target as HTMLElement).closest('wa-button')) ongrab(e, t.block, t.name)
  }
</script>

<wa-input data-live placeholder="Search blocks" aria-label="Search blocks" with-clear value={search} oninput={(e: Event) => (search = value(e))}>
  <wa-icon slot="start" name="magnifying-glass"></wa-icon>
</wa-input>
<KindChips bind:kind />
<div class="picks">
  {#each shown as { thing: t, hit, had } (t.key)}
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div class={['pick', { had, drags: ongrab && !had }]} style="--level: var(--uf-level-{t.project_id ? 'project' : 'company'})" onpointerdown={had ? undefined : (e) => grab(e, t)}>
      <span class="icon" title={what(t)}><wa-icon name={t.icon}></wa-icon></span>
      <span class="grow">
        <b class="anywhere">{#each [...t.name] as c, i (i)}{#if hit.at.includes(i)}<mark>{c}</mark>{:else}{c}{/if}{/each}</b>
        <small class="quiet cut">{had ? `Here already, ${had}` : `${t.project_id ? projectName : 'Company'} · ${what(t)}${t.about ? ` · ${t.about}` : ''}`}</small>
      </span>
      {#if !had}
        <wa-button size="s" appearance="plain" title="Add {t.name}" onclick={() => onpick(t.block)}><wa-icon name="plus" label="Add {t.name}"></wa-icon></wa-button>
      {/if}
    </div>
  {:else}
    <p class="quiet small">{search || kind ? 'Nothing like that.' : 'No blocks to choose from yet.'}</p>
  {/each}
</div>
<div class="row tight">
  <wa-button size="s" onclick={() => onwrite('text')}><wa-icon slot="start" name="pen"></wa-icon> Write instructions</wa-button>
  <wa-button size="s" onclick={() => onwrite('group')}><wa-icon slot="start" name="layer-group"></wa-icon> New group</wa-button>
</div>

<style>
  .picks {
    display: grid;
    align-content: start;
    gap: var(--wa-space-2xs);
    min-height: 0;
    overflow-y: auto;
  }
  .pick {
    display: flex;
    align-items: center;
    gap: var(--wa-space-xs);
    min-width: 0;
    min-height: var(--uf-block-row);
    padding: var(--wa-space-2xs) var(--wa-space-2xs) var(--wa-space-2xs) var(--uf-space-sm);
    background: var(--uf-sunken);
    border-radius: var(--uf-radius-control);
  }
  .drags {
    cursor: grab;
    user-select: none;
    -webkit-user-select: none;
  }
  .drags:hover {
    background: var(--uf-hover);
    box-shadow: var(--uf-shadow-tab);
  }
  .had {
    opacity: 0.6;
  }
  .grow {
    display: grid;
    min-width: 0;
  }
  b {
    font-weight: var(--wa-font-weight-semibold);
  }
  mark {
    padding: 0;
    background: none;
    color: var(--wa-color-brand-on-quiet);
    font-weight: var(--wa-font-weight-heading);
  }
  .icon {
    display: grid;
    place-items: center;
    width: 26px;
    height: 26px;
    flex: none;
    border-radius: var(--uf-radius-chip);
    background: var(--uf-tray);
    color: var(--level);
    font-size: var(--uf-icon-s);
  }
</style>
