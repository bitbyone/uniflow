<script lang="ts">
  // Which kinds of blocks a list shows.
  import type { BlockKind } from '#lib/types.ts'
  import { kindName } from './blocks.ts'

  let { kind = $bindable() }: { kind: BlockKind | '' } = $props()

  const kinds: [BlockKind | '', string][] = [['', 'All'], ...(['text', 'doc', 'skill', 'mcp', 'group'] as const).map((k): [BlockKind, string] => [k, kindName[k]])]
</script>

<div class="chips" role="group" aria-label="Kind">
  {#each kinds as [k, name] (k)}
    <button type="button" class:on={kind === k} aria-pressed={kind === k} onclick={() => (kind = k)}>{name}</button>
  {/each}
</div>

<style>
  .chips {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
  }
  button {
    height: auto;
    min-height: 28px;
    padding: 3px 10px;
    border: 0;
    border-radius: var(--uf-radius-control);
    background: var(--uf-tray);
    color: var(--wa-color-text-quiet);
    font: inherit;
    font-size: var(--wa-font-size-s);
    font-weight: var(--wa-font-weight-semibold);
    cursor: pointer;
  }
  .on {
    background: var(--uf-card);
    color: var(--wa-color-text-normal);
    box-shadow: var(--uf-shadow-tab);
  }
  @media (max-width: 700px) {
    button {
      min-height: 34px;
    }
  }
</style>
