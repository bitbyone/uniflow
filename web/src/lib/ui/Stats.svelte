<script lang="ts">
  // The numbers a page starts with, in one row.
  import type { Snippet } from 'svelte'

  let { children }: { children: Snippet } = $props()
</script>

<div>{@render children()}</div>

<style>
  div {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(11rem, 100%), 1fr));
    gap: var(--uf-gap);
  }
  @media (max-width: 700px) {
    div {
      grid-template-columns: 1fr 1fr;
    }
    div :global(.note) {
      display: none;
    }
    div :global(.label) {
      grid-row: 1 / 3;
      align-self: center;
      white-space: normal;
    }
  }
</style>
