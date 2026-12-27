<script lang="ts">
  // What is dragged, under the pointer, and where it would go.
  import type { Dragging } from './dragging.svelte.ts'

  let { dragging }: { dragging: Dragging } = $props()

  const d = $derived(dragging.now?.moved ? dragging.now : null)
  const r = $derived(d?.to?.rect)
</script>

{#if d}
  <div class="ghost" style="left: {d.x + 12}px; top: {d.y + 8}px">{d.name}</div>
  {#if d.to && r}
    {#if d.to.into}
      <div class="mark into" style="left: {r.left}px; top: {r.top}px; width: {r.width}px; height: {r.height}px"></div>
    {:else}
      <div class="mark" style="left: {r.left}px; top: {(d.to.before ? r.top : r.bottom) - 2}px; width: {r.width}px"></div>
    {/if}
  {/if}
{/if}

<style>
  .ghost {
    position: fixed;
    z-index: 50;
    max-width: 260px;
    padding: var(--uf-space-sm) var(--wa-space-m);
    background: var(--uf-card);
    border-radius: var(--uf-radius-control);
    box-shadow: var(--uf-shadow-pop);
    font-weight: var(--wa-font-weight-semibold);
    pointer-events: none;
  }
  .mark {
    position: fixed;
    z-index: 49;
    height: 3px;
    background: var(--wa-color-brand-50);
    border-radius: 3px;
    pointer-events: none;
  }
  .mark.into {
    background: transparent;
    box-shadow: 0 0 0 2px var(--wa-color-brand-50);
    border-radius: var(--uf-radius-card);
  }
</style>
