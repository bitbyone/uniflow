<script lang="ts">
  // Nothing here yet, and what would be.
  import type { Snippet } from 'svelte'

  let { icon = 'folder', children }: { icon?: string; children: Snippet } = $props()
</script>

<div class="empty">
  <wa-icon name={icon}></wa-icon>
  <div>{@render children()}</div>
</div>

<style>
  .empty {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--wa-space-s);
    max-width: 34rem;
    margin: 0 auto;
    padding: var(--wa-space-xl) var(--uf-card-pad);
    color: var(--wa-color-text-quiet);
    font-size: var(--wa-font-size-s);
    text-align: center;
  }
  wa-icon {
    font-size: 1.25rem;
    opacity: 0.5;
  }
</style>
