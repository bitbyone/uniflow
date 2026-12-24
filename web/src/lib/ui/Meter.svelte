<script lang="ts">
  // How much of something is used, and in words beside.
  import type { Snippet } from 'svelte'

  let { label, value, children }: { label: string; value: number; children?: Snippet } = $props()
</script>

<div class="meter">
  <span>{label}</span>
  <wa-progress-bar {label} {value}></wa-progress-bar>
  <span class="quiet num">{#if children}{@render children()}{:else}{value}%{/if}</span>
</div>

<style>
  .meter {
    display: grid;
    grid-template-columns: 4rem 1fr 9rem;
    align-items: center;
    gap: var(--wa-space-s);
    font-size: var(--wa-font-size-s);
  }
</style>
