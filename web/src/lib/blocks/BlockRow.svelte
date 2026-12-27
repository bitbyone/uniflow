<script lang="ts">
  // A row of the Blocks page: what it is, its name, a few words on it, and
  // a menu of what one can do.
  import type { Snippet } from 'svelte'

  let { icon, title, name, about, off = false, open, onopen, acts, onact, children }: {
    icon: string
    title?: string
    name: string
    about: string
    // Turned off, for who looks.
    off?: boolean
    // Whether what it holds is shown, when it holds something.
    open?: boolean
    onopen: () => void
    acts: { value: string; label: string; icon: string; danger?: boolean }[]
    onact: (value: string) => void
    // Beside its name.
    children?: Snippet
  } = $props()
</script>

<div class={['row', { off }]}>
  <span class="icon" {title}><wa-icon name={icon}></wa-icon></span>
  <button type="button" class="name" onclick={onopen} aria-expanded={open}>
    <b class="anywhere">{name}</b>
    <span class="sub">{about}</span>
  </button>
  {#if children}<span class="tags">{@render children()}</span>{/if}
  {#if acts.length}
    <wa-dropdown placement="bottom-end" onwa-select={(e: CustomEvent<{ item: { value: string } }>) => onact(e.detail.item.value)}>
      <wa-button slot="trigger" size="s" appearance="plain" title="What to do with {name}"><wa-icon name="ellipsis" label="What to do with {name}"></wa-icon></wa-button>
      {#each acts as a (a.value)}<wa-dropdown-item value={a.value} variant={a.danger ? 'danger' : undefined}><wa-icon slot="icon" name={a.icon}></wa-icon>{a.label}</wa-dropdown-item>{/each}
    </wa-dropdown>
  {/if}
</div>

<style>
  .row {
    display: flex;
    align-items: center;
    gap: var(--wa-space-xs);
    min-height: var(--uf-block-row);
    padding: var(--wa-space-2xs) var(--wa-space-2xs) var(--wa-space-2xs) var(--uf-space-sm);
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
    height: auto;
    padding: var(--wa-space-3xs) 0;
    border: 0;
    background: none;
    color: inherit;
    font: inherit;
    text-align: start;
    cursor: pointer;
  }
  .name b {
    display: block;
    font-weight: var(--wa-font-weight-semibold);
  }
  .off b {
    color: var(--wa-color-text-quiet);
    text-decoration: line-through;
  }
  .sub {
    display: block;
    overflow: hidden;
    color: color-mix(in oklab, var(--wa-color-text-quiet), var(--wa-color-text-normal) 35%);
    font-size: var(--wa-font-size-xs);
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .tags {
    display: flex;
    flex-wrap: wrap;
    justify-content: flex-end;
    gap: var(--wa-space-2xs);
  }
  @media (max-width: 700px) {
    .sub {
      display: -webkit-box;
      -webkit-box-orient: vertical;
      -webkit-line-clamp: 2;
      line-clamp: 2;
      white-space: normal;
    }
    /* What is wrong goes under the name, which would have no room. */
    .row:has(:global(.warn), .tags > :global(wa-button)) {
      flex-wrap: wrap;
    }
    .row:has(:global(.warn), .tags > :global(wa-button)) .name {
      flex-basis: calc(100% - 90px);
    }
    .row:has(:global(.warn), .tags > :global(wa-button)) .tags {
      order: 1;
      flex-basis: 100%;
      justify-content: flex-start;
      padding: 0 0 var(--wa-space-2xs) calc(var(--uf-tile) + var(--wa-space-xs));
    }
  }
</style>
