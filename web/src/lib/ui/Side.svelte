<script lang="ts">
  // A card beside the page's work that opens for one thing of it and
  // closes. It stays as the page scrolls and scrolls by itself; where
  // there is no room beside, it covers the page.
  import type { Snippet } from 'svelte'
  import IconButton from './IconButton.svelte'

  let { title, onclose, actions, children, foot }: { title: string; onclose: () => void; actions?: Snippet; children: Snippet; foot?: Snippet } = $props()
</script>

<aside>
  <header>
    <h2 class="grow anywhere">{title}</h2>
    {@render actions?.()}
    <IconButton icon="xmark" label="Close" onclick={onclose} />
  </header>
  <div class="body stack tight">{@render children()}</div>
  {#if foot}<footer class="row tight">{@render foot()}</footer>{/if}
</aside>

<style>
  aside {
    position: sticky;
    top: var(--uf-sticky-top);
    display: flex;
    flex-direction: column;
    max-height: calc(100dvh - 2 * var(--uf-sticky-top));
    background: var(--uf-card);
    border-radius: var(--uf-radius-card);
    box-shadow: var(--uf-shadow-card);
  }
  header {
    display: flex;
    align-items: center;
    gap: var(--wa-space-xs);
    min-height: var(--uf-card-head);
    padding-inline: var(--uf-card-pad) var(--uf-space-sm);
  }
  .body {
    flex: 1;
    min-height: 0;
    padding: 0 var(--uf-card-pad) var(--uf-card-pad);
    overflow-y: auto;
  }
  footer {
    padding: var(--wa-space-xs) var(--uf-card-pad);
    border-top: 1px solid var(--uf-line);
  }
  @media (max-width: 1000px) {
    aside {
      position: fixed;
      inset: 0;
      z-index: 100;
      max-height: none;
      border-radius: 0;
    }
  }
</style>
