<script lang="ts">
  // One level of the editor: whose blocks they are, what one can do with
  // them, and the blocks.
  import type { Snippet } from 'svelte'
  import type { LevelKind } from './blocks.ts'

  let { kind, title, note = '', actions, children }: {
    // Its colour.
    kind: LevelKind | 'uniflow'
    title: string
    note?: string
    actions?: Snippet
    children: Snippet
  } = $props()
</script>

<section style="--level: var(--uf-level-{kind})">
  <div class="head">
    <i class="dot"></i><h2>{title}</h2>
    {#if note}<span class="quiet tiny">{note}</span>{/if}
    <span class="grow"></span>
    {@render actions?.()}
  </div>
  {@render children()}
</section>

<style>
  section {
    display: grid;
    gap: var(--uf-space-sm);
    min-width: 0;
  }
  .head {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-xs);
    min-height: 30px;
  }
  h2 {
    margin: 0;
    font-size: var(--wa-font-size-m);
  }
  .dot {
    width: 9px;
    height: 9px;
    flex: none;
    background: var(--level);
    border-radius: 3px;
  }
</style>
