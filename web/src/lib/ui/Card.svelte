<script lang="ts">
  // A card: a head with what one can do, and a body. flush leaves the
  // body's edges to what is in it, a table or a list.
  import type { Snippet } from 'svelte'

  let { title = '', hint = '', flush = false, href, head, actions, children, class: klass = '' }: {
    title?: string
    // A few quiet words after the title.
    hint?: string
    flush?: boolean
    // A card that is a link leads there whole.
    href?: string
    head?: Snippet
    actions?: Snippet
    children?: Snippet
    class?: string
  } = $props()
</script>

<svelte:element this={href ? 'a' : 'section'} {href} class={['card', klass, { link: href }]}>
  {#if title || head || actions}
    <header>
      {#if title}<h2>{title}</h2>{/if}
      {#if hint}<span class="quiet small cut">{hint}</span>{/if}
      {@render head?.()}
      {#if actions}<div class="actions">{@render actions()}</div>{/if}
    </header>
  {/if}
  {#if children}
    <div class={['body', { flush, headless: !title && !head && !actions }]}>{@render children()}</div>
  {/if}
</svelte:element>

<style>
  .card {
    display: block;
    min-width: 0;
    background: var(--uf-card);
    border-radius: var(--uf-radius-card);
    box-shadow: var(--uf-shadow-card);
  }
  .link {
    color: inherit;
    text-decoration: none;
    transition: box-shadow 0.15s, transform 0.15s;
  }
  .link:hover {
    box-shadow: var(--uf-shadow-card-hover);
    transform: translateY(-1px);
  }
  header {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-2xs) var(--wa-space-s);
    min-height: var(--uf-card-head);
    padding: var(--wa-space-2xs) var(--uf-card-pad);
  }
  .actions {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-xs);
    margin-inline-start: auto;
    font-size: var(--wa-font-size-s);
    font-weight: var(--wa-font-weight-semibold);
  }
  .actions > :global(a) {
    color: var(--wa-color-text-quiet);
  }
  .body {
    padding: 0 var(--uf-card-pad) var(--uf-card-pad);
  }
  .headless {
    padding-top: var(--uf-card-pad);
  }
  .flush {
    padding: 0;
    /* clip, not hidden: a bar in it may stick to the window. */
    overflow: clip;
    border-radius: 0 0 var(--uf-radius-card) var(--uf-radius-card);
  }
  .flush.headless {
    border-radius: var(--uf-radius-card);
  }
  .flush.headless > :global(:first-child > li:first-child) {
    border-top: none;
  }
</style>
