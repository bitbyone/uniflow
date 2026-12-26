<script lang="ts">
  // A block as the level gets it, with what is in it when it is a group.
  // Its menu says what may be done to it here.
  import { about, kindIcon, kindName, levelKind, sameLevel, type Container } from './blocks.ts'
  import { actIcon, type Act, type EditorCtx } from './editor.ts'
  import type { BlockAgent, BlockNode, MissingLink } from '#lib/types.ts'
  import Self from './Row.svelte'

  let { node, container, index, editable, ctx }: {
    node: BlockNode
    container: Container
    index: number
    // Whether the container is this level's to change.
    editable: boolean
    ctx: EditorCtx
  } = $props()

  const b = $derived(node.block)
  const placedHere = $derived(sameLevel(node.level, ctx.own))
  const hidden = $derived(!!node.off_at || node.repeated || node.under)
  // A group's blocks are this level's to change when the group is.
  const inner = $derived(b.kind === 'group' && editable && ctx.bs.mine(b) && !hidden && !node.replaced_at)
  // One with something missing inside opens on its own.
  const within = (n: BlockNode): boolean => (n.blocks ?? []).some((k) => ctx.links.some((l) => l.block === k.block.id) || within(k))
  const open = $derived(ctx.opened.has(b.id) || within(node))
  const used = $derived(ctx.bs.usedIn(b.id, ctx.names).length)
  // One line for all that leads to one thing.
  const missing = $derived.by(() => {
    const out: { link: MissingLink; texts: string[] }[] = []
    for (const l of hidden ? [] : ctx.links.filter((l) => l.block === b.id)) {
      const same = !l.gone && out.find((x) => !x.link.gone && x.link.from === l.from && (l.source_id ? x.link.source_id === l.source_id : x.link.item_id === l.item_id))
      if (same) same.texts.push(l.text)
      else out.push({ link: l, texts: [l.text] })
    }
    return out
  })
  const lacking = $derived(hidden ? [] : ctx.lacking(b.id))
  const agentName = (a: BlockAgent) => ctx.levelOf({ persona: a.persona, project_id: a.project_id }).replace(/^Only /, '')
  const selecting = $derived(ctx.selection !== null && container === 'list' && editable)
  const name = $derived(b.name || kindName[b.kind])

  const acts = $derived.by((): [Act, string][] => {
    const out: [Act, string][] = [[editable && !node.replaced_at ? 'edit' : 'show', editable && !node.replaced_at ? 'Edit' : 'Show']]
    const o = ctx.bs.override(node.block_id)
    // What the level inherits, or what is in a group, it may turn off or
    // replace for itself.
    if (!(placedHere && container === 'list')) {
      if (o?.off) out.push(['on', 'Turn on here'])
      else if (!hidden) out.push(['off', 'Turn off here'])
      if (o?.replacement) out.push(['original', 'Use the original'])
      else if (b.kind === 'text' && !hidden) out.push(['replace', 'Replace only here'])
    } else if (node.replaced_at && sameLevel(node.replaced_at, ctx.own)) {
      out.push(['original', 'Use the original'])
    }
    if (editable) {
      const items = ctx.bs.items(container)
      if (index > 0) out.push(['up', 'Move up'])
      if (index < items.length - 1) out.push(['down', 'Move down'])
      if (b.kind === 'group' && container === 'list' && ctx.bs.mine(b)) out.push(['apart', 'Take the group apart'])
      if (!b.library && (b.kind === 'text' || b.kind === 'group')) out.push(['library', 'Keep in Blocks'])
      out.push(['remove', container === 'list' ? 'Remove from here' : `Remove from ${ctx.bs.block(container)?.name ?? 'the group'}`])
    }
    return out
  })
</script>

<div class={['block', { hidden, inherited: !placedHere, holds: b.kind === 'group' && open }]} style="--level: var(--uf-level-{levelKind(node.level)})">
  <div class={['row', { hit: ctx.hit === b.id }]} data-drop={editable ? '' : undefined} data-container={String(container)} data-index={index}
    data-group={inner ? b.id : undefined}>
    {#if selecting}
      <wa-checkbox checked={ctx.selection?.includes(node.block_id)} onchange={() => ctx.select(node.block_id)} aria-label="Select {name}"></wa-checkbox>
    {:else if editable}
      <button type="button" class="grip" aria-label="Move {name}; arrow keys move it" onpointerdown={(e) => ctx.grab(e, node.block_id, container)}
        onkeydown={(e) => ctx.key(e, node.block_id, container, index)}><wa-icon name="grip-vertical"></wa-icon></button>
    {/if}
    <span class="icon" title={kindName[b.kind]}><wa-icon name={b.kind === 'doc' && b.source_id ? 'folder' : kindIcon[b.kind]}></wa-icon></span>
    <button type="button" class="name" onclick={() => ctx.act(editable && !node.replaced_at ? 'edit' : 'show', node, container, index)}>
      <b class="anywhere">{name}</b>
      <span class="sub">{about(node, b, ctx.levelOf, ctx.own)}</span>
    </button>
    {#if node.replaced_at}<span class="tag brand">replaced{sameLevel(node.replaced_at, ctx.own) ? ' here' : ''}</span>{/if}
    {#if lacking.length}
      <a class="tag warn" href="/projects/{lacking[0]!.project_id}/team/{encodeURIComponent(lacking[0]!.persona)}" title="It leads to something they do not get: {lacking.map(agentName).join(', ')}">
        {lacking.length === 1 ? 'misses something in' : `misses something in ${lacking.length} places`}{lacking.length === 1 ? ` ${agentName(lacking[0]!)}` : ''}
      </a>
    {/if}
    {#if used > 1 && editable}<span class="tag" title={ctx.bs.usedIn(b.id, ctx.names).join(', ')}>in {used} places</span>{/if}
    {#if b.kind === 'group'}
      <button type="button" class={['twist', { open }]} aria-expanded={open} aria-label="Show what is in {name}" onclick={() => ctx.toggle(b.id)}>
        <wa-icon name="chevron-right"></wa-icon>
      </button>
    {/if}
    <wa-dropdown placement="bottom-end" onwa-select={(e: CustomEvent<{ item: { value: string } }>) => ctx.act(e.detail.item.value as Act, node, container, index)}>
      <wa-button slot="trigger" size="s" appearance="plain" title="What to do with {name}"><wa-icon name="ellipsis" label="What to do with {name}"></wa-icon></wa-button>
      {#each acts as [a, label] (a)}
        <wa-dropdown-item value={a} variant={a === 'remove' ? 'danger' : undefined}><wa-icon slot="icon" name={actIcon[a]}></wa-icon>{label}</wa-dropdown-item>
      {/each}
      {#if inner}<wa-dropdown-item value="add-into"><wa-icon slot="icon" name="plus"></wa-icon>Add to {name}</wa-dropdown-item>{/if}
    </wa-dropdown>
  </div>
  {#each missing as { link: l, texts } (texts.join())}
    <div class="missing small">
      <span class="anywhere">{#if l.from}{l.from} links to {/if}<b>{texts.join(', ')}</b>{l.gone ? ', which is not there.' : ', which it does not get here.'}</span>
      {#if !l.gone}
        <span class="fixes">
          {#if container !== 'list' && ctx.mayHold(l, container)}
            <wa-button size="s" onclick={() => ctx.fix(l, container, true)}>Add {l.folder || l.name} to {ctx.bs.block(container)?.name}</wa-button>
          {/if}
          <wa-button size="s" onclick={() => ctx.fix(l, 'list', true)}>Add {l.folder || l.name} here</wa-button>
          {#if l.folder && l.item_id && texts.length === 1}
            <wa-button size="s" appearance="plain" onclick={() => ctx.fix(l, 'list', false)}>Only {l.name}</wa-button>
          {/if}
        </span>
      {/if}
    </div>
  {/each}
  {#if b.kind === 'group' && open}
    <div class="kids">
      {#each node.blocks ?? [] as kid, i (kid.block_id)}
        <Self node={kid} container={b.id} index={i} editable={inner} {ctx} />
      {/each}
      {#if inner}
        <button type="button" class="add" data-drop="" data-container={String(b.id)} data-index={(b.blocks ?? []).length}
          onclick={() => ctx.act('add-into', node, container, index)}>+ Add to {name}</button>
      {:else if !(node.blocks ?? []).length}
        <span class="quiet small">Empty</span>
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
  .block.holds {
    background: var(--uf-block-open);
  }
  .block.inherited {
    background: var(--uf-block-inherited);
    box-shadow: 0 0 0 1px var(--uf-line);
  }
  /* A step from what it is in, however deep that is. */
  .kids :global(.block) {
    background: var(--uf-block-step);
    border-radius: var(--uf-radius-control);
  }
  .kids :global(.block:not(.inherited)) {
    box-shadow: var(--uf-shadow-tab);
  }
  .row {
    display: flex;
    align-items: center;
    gap: var(--wa-space-xs);
    min-height: var(--uf-block-row);
    padding: var(--wa-space-2xs) var(--wa-space-2xs) var(--wa-space-2xs) var(--wa-space-xs);
    border-radius: inherit;
  }
  .row.hit {
    box-shadow: 0 0 0 2px var(--wa-color-brand-50);
  }
  .grip {
    display: grid;
    place-items: center;
    width: 24px;
    height: 32px;
    flex: none;
    color: var(--wa-color-text-quiet);
    cursor: grab;
    touch-action: none;
    border-radius: var(--uf-radius-chip);
    font-size: var(--uf-icon-s);
  }
  .grip:hover {
    background: var(--uf-hover);
  }
  .icon {
    display: grid;
    place-items: center;
    width: var(--uf-tile);
    height: var(--uf-tile);
    flex: none;
    border-radius: var(--uf-radius-chip);
    background: var(--uf-tray);
    color: var(--level);
    font-size: var(--uf-icon-s);
  }
  .name {
    display: block;
    flex: 1;
    min-width: 0;
    /* Web Awesome gives every button the height of a control. */
    height: auto;
    padding: var(--wa-space-3xs) 0;
    text-align: left;
  }
  .name b {
    display: block;
    font-weight: var(--wa-font-weight-semibold);
  }
  .sub {
    display: block;
    overflow: hidden;
    /* Legible on the lightest block too. */
    color: color-mix(in oklab, var(--wa-color-text-quiet), var(--wa-color-text-normal) 35%);
    font-size: var(--wa-font-size-xs);
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .hidden > .row .name b {
    color: var(--wa-color-text-quiet);
    text-decoration: line-through;
  }
  .hidden > .row .icon {
    opacity: 0.5;
  }
  .missing {
    display: grid;
    gap: var(--wa-space-xs);
    margin: 0 var(--uf-space-sm) var(--uf-space-sm);
    padding: var(--uf-space-sm) var(--wa-space-s);
    background: var(--uf-waiting-fill);
    color: var(--uf-waiting-text);
    border-radius: var(--uf-radius-control);
  }
  .fixes {
    display: flex;
    flex-wrap: wrap;
    gap: var(--wa-space-2xs);
  }
  .twist {
    display: grid;
    place-items: center;
    width: 32px;
    height: 32px;
    flex: none;
    color: var(--wa-color-text-quiet);
    border-radius: var(--uf-radius-chip);
  }
  .twist wa-icon {
    font-size: var(--uf-icon-s);
    transition: rotate 0.15s;
  }
  .twist.open wa-icon {
    rotate: 90deg;
  }
  .kids {
    display: grid;
    gap: var(--wa-space-xs);
    padding: var(--wa-space-3xs) var(--uf-space-sm) var(--uf-space-sm);
  }
  .add {
    justify-self: start;
    min-height: 30px;
    padding: 0 var(--wa-space-xs);
    color: var(--wa-color-brand-on-quiet);
    font-size: var(--wa-font-size-s);
    font-weight: var(--wa-font-weight-semibold);
  }
  button {
    border: 0;
    background: none;
    color: inherit;
    font: inherit;
    cursor: pointer;
  }
  @media (prefers-reduced-motion: reduce) {
    .twist wa-icon {
      transition: none;
    }
  }
  @media (max-width: 700px) {
    .sub {
      display: -webkit-box;
      -webkit-box-orient: vertical;
      -webkit-line-clamp: 2;
      line-clamp: 2;
      white-space: normal;
    }
  }
</style>
