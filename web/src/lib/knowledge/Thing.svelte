<script lang="ts">
  // One thing that can be given, in a card: to be dragged onto whom it is
  // for, with its buttons at the end. head for one that holds others.
  import type { Snippet } from 'svelte'

  let { name, about, head = false, ondrag, ondragend, children }: {
    name: string
    about?: Snippet
    head?: boolean
    ondrag: (e: DragEvent) => void
    ondragend: () => void
    children: Snippet
  } = $props()
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class={['thing', { head }]} draggable="true" ondragstart={ondrag} {ondragend}>
  <span class="grip quiet"><wa-icon name="grip-vertical"></wa-icon></span>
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
    cursor: grab;
  }
  .thing:hover {
    background: var(--uf-hover);
  }
  .thing.head {
    min-height: var(--uf-card-head);
    border-top: none;
    background: none;
  }
  .grip {
    margin-inline-start: -4px;
    font-size: var(--uf-icon-s);
    opacity: 0.6;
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
  /* A phone: things are given by their menu, and the buttons of one that
     holds others go under its name. */
  @media (max-width: 700px) {
    .grip {
      display: none;
    }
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
