<script lang="ts">
  // The map itself: sources on the left, what comes from them in the
  // middle, the persona and its agent on the right. A node opens its
  // detail; things of the library are dropped anywhere on it.
  import { about } from '#lib/format.ts'
  import { nodeHeight, place, scopeName, type MapNode, type PersonaMap, type Section } from './map.ts'

  let { map, who, selected, dragging, onselect, onadd, ondrop }: {
    map: PersonaMap
    who: MapNode[]
    selected: string
    dragging: boolean
    onselect: (id: string) => void
    onadd: (s: Exclude<Section, 'told'>) => void
    ondrop: () => void
  } = $props()

  let width = $state(0)
  let over = $state(false)
  const placed = $derived(place(map, who, width))
  const near = $derived(new Set(placed.edges.filter((e) => e.from === selected || e.to === selected).flatMap((e) => [e.from, e.to])))
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="map" class:dragging class:over={dragging && over} bind:clientWidth={width} style="height: {placed.height}px"
  ondragover={(e) => { if (dragging) { e.preventDefault(); over = true } }}
  ondragleave={(e) => { if (!e.currentTarget.contains(e.relatedTarget as Node | null)) over = false }}
  ondrop={(e) => { e.preventDefault(); over = false; if (dragging) ondrop() }}>
  {#if width}
    <svg {width} height={placed.height} aria-hidden="true">
      {#each placed.edges as e (`${e.from}>${e.to}`)}
        <path d={e.d} class="edge {e.scope}" class:out={e.out} class:lit={e.from === selected || e.to === selected} />
      {/each}
    </svg>
    {#each placed.titles as t (t.id)}
      <div class="title" style="left: {t.x}px; top: {t.y}px; width: {t.w}px">
        <h2>{t.title}</h2>
        {#if t.id !== 'told'}
          {@const id = t.id}
          <wa-button size="s" appearance="plain" onclick={() => onadd(id)}><wa-icon name="plus" label="Add to {t.title}"></wa-icon></wa-button>
        {/if}
      </div>
      {#if t.empty}<div class="none quiet" style="left: {t.x}px; top: {t.y + 34}px; width: {t.w}px">None yet: drag one here, or add it with +</div>{/if}
    {/each}
    {#each placed.nodes as n (n.id)}
      <button class="node {n.scope}" class:out={n.out} class:empty={n.empty} class:selected={selected === n.id} class:near={near.has(n.id)}
        style="left: {n.x}px; top: {n.y}px; width: {n.w}px; height: {nodeHeight}px" aria-pressed={selected === n.id} title="{n.title}: {n.sub}" onclick={() => onselect(n.id)}>
        <wa-icon name={n.icon}></wa-icon>
        <span class="text">
          <b>{n.title}</b>
          <span class="quiet">{n.sub}</span>
        </span>
        {#if n.tokens}
          <span class="tokens">
            {about(n.tokens)}
            {#if n.onUse}<span class="quiet">+{about(n.onUse).slice(2)} if read</span>{/if}
          </span>
        {/if}
      </button>
    {/each}
  {/if}
</div>
<div class="legend quiet">
  {#each ['here', 'team', 'everywhere', 'builtin'] as const as s (s)}<span><i class={s}></i> {scopeName[s]}</span>{/each}
</div>

<style>
  .map,
  .legend {
    --everywhere: #6250d6;
    --team: #eb6834;
    --here: #1baf7a;
    --builtin: #8a8984;
  }
  :global(html.wa-dark) .map,
  :global(html.wa-dark) .legend {
    --everywhere: #9085e9;
    --team: #d95926;
    --here: #199e70;
    --builtin: #8f8e88;
  }
  .map {
    position: relative;
    border-radius: var(--wa-border-radius-m);
  }
  .map.dragging {
    outline: 2px dashed var(--wa-color-brand-border-normal);
    outline-offset: 6px;
  }
  .map.over {
    background: var(--wa-color-brand-fill-quiet);
  }
  .everywhere { --scope: var(--everywhere); }
  .team { --scope: var(--team); }
  .here { --scope: var(--here); }
  .builtin { --scope: var(--builtin); }
  svg {
    position: absolute;
    inset: 0;
    max-width: none;
    pointer-events: none;
  }
  .edge {
    fill: none;
    stroke: var(--scope);
    stroke-width: 1.5;
    opacity: 0.55;
  }
  .edge.out {
    stroke-dasharray: 4 4;
    opacity: 0.4;
  }
  .edge.lit {
    stroke-width: 3;
    opacity: 1;
  }
  .title {
    position: absolute;
    display: flex;
    align-items: center;
    height: 32px;
  }
  .title h2 {
    flex: 1;
    margin: 0;
    font-size: var(--wa-font-size-s);
  }
  .none {
    position: absolute;
    font-size: var(--wa-font-size-s);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .node {
    position: absolute;
    display: flex;
    align-items: center;
    gap: var(--wa-space-xs);
    box-sizing: border-box;
    margin: 0;
    padding: 0 var(--wa-space-s);
    font: inherit;
    font-size: var(--wa-font-size-s);
    line-height: 1.35;
    text-align: left;
    color: var(--wa-color-text-normal);
    background: var(--wa-color-surface-default);
    border: 1px solid var(--wa-color-surface-border);
    border-left: 4px solid var(--scope);
    border-radius: var(--wa-border-radius-m);
    cursor: pointer;
  }
  .node:hover,
  .node.near {
    border-color: var(--scope);
  }
  .node.selected,
  .node:focus-visible {
    outline: 2px solid var(--wa-color-brand-border-loud);
    outline-offset: 1px;
  }
  .node.out {
    border-style: dashed;
    border-left-style: solid;
    background: transparent;
  }
  .node.out b {
    color: var(--wa-color-text-quiet);
    text-decoration: line-through;
  }
  .node.empty {
    border-style: dashed;
    background: transparent;
  }
  .node wa-icon {
    flex: none;
    color: var(--wa-color-text-quiet);
  }
  .text {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-width: 0;
  }
  .text > * {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .tokens {
    display: flex;
    flex: none;
    flex-direction: column;
    align-items: flex-end;
    font-variant-numeric: tabular-nums;
  }
  .tokens .quiet {
    font-size: var(--wa-font-size-xs);
  }
  .legend {
    display: flex;
    flex-wrap: wrap;
    gap: var(--wa-space-2xs) var(--wa-space-m);
    margin-top: var(--wa-space-m);
    font-size: var(--wa-font-size-s);
  }
  .legend i {
    display: inline-block;
    width: 14px;
    height: 4px;
    margin-right: 2px;
    vertical-align: middle;
    background: var(--scope);
    border-radius: 2px;
  }
</style>
