<script lang="ts">
  // One skill, document, source or server, in a card, with its buttons at
  // the end. head for one that holds others.
  import type { Snippet } from 'svelte'

  let { name, about, head = false, children }: {
    name: string
    about?: Snippet
    head?: boolean
    children: Snippet
  } = $props()
</script>

<div class={['thing', { head }]}>
  <div class="about">
    <b class="anywhere">{name}</b>
    {#if about}<div class="quiet tiny cut">{@render about()}</div>{/if}
  </div>
  <div class="buttons">{@render children()}</div>
</div>

<style>
  .thing {
    display: flex;
    align-items: center;
    gap: var(--wa-space-xs);
    padding: 6px var(--uf-card-pad);
    border-top: 1px solid var(--uf-line);
    font-size: var(--wa-font-size-s);
  }
  .thing:hover {
    background: var(--uf-hover);
  }
  .thing.head {
    min-height: var(--uf-card-head);
    border-top: none;
    background: none;
  }
  .about {
    flex: 1;
    min-width: 0;
  }
  b {
    font-weight: var(--wa-font-weight-semibold);
  }
  .head b {
    font-size: var(--wa-font-size-m);
    font-weight: var(--wa-font-weight-heading);
  }
  .buttons {
    display: flex;
    align-items: center;
    gap: 2px;
    margin-inline-end: -6px;
  }
  /* A phone: the buttons of one that holds others go under its name. */
  @media (max-width: 700px) {
    .head {
      flex-wrap: wrap;
    }
    .head .about {
      flex-basis: 100%;
    }
    .head .buttons {
      margin-inline-start: -6px;
    }
  }
</style>
