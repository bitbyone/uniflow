<script lang="ts" module>
  import type { Persona } from '#lib/types.ts'

  // href for a tab that is a page, value for one that is a view of this
  // page.
  export interface Tab {
    label: string
    // Whose it is.
    persona?: Persona
    href?: string
    value?: string
    count?: number
    // How many things there wait for the person.
    waiting?: number
  }
</script>

<script lang="ts">
  import { page } from '$app/state'
  import Avatar from './Avatar.svelte'

  let { tabs, value, onpick, small = false, wide = false }: { tabs: Tab[]; value?: string; onpick?: (value: string) => void; small?: boolean; wide?: boolean } = $props()

  // Of the pages that hold this one, the nearest.
  const at = $derived(
    tabs.map((t) => t.href ?? '').filter((h) => h && (page.url.pathname === h || page.url.pathname.startsWith(`${h}/`))).sort((a, b) => b.length - a.length)[0],
  )

  // The one that is on is in sight, where they do not all fit.
  let box = $state<HTMLElement>()
  $effect(() => {
    void at
    void value
    const on = box?.querySelector<HTMLElement>('.on')
    if (box && on) box.scrollLeft = on.offsetLeft - (box.clientWidth - on.offsetWidth) / 2
  })
</script>

<div class={['tabs', { small, wide }]} bind:this={box}>
  {#each tabs as t (t.href ?? t.value)}
    {#snippet inside()}{#if t.persona}<Avatar tiny icon={t.persona.icon} face={t.persona.face} />{/if}{t.label}{#if t.count !== undefined}<span class="count">{t.count}</span>{/if}{#if t.waiting}<span class="waiting">{t.waiting}</span>{/if}{/snippet}
    {#if t.href}
      <a href={t.href} class:on={t.href === at} aria-current={t.href === at ? 'page' : undefined}>{@render inside()}</a>
    {:else}
      <button type="button" class:on={t.value === value} aria-pressed={t.value === value} onclick={() => onpick?.(t.value ?? '')}>{@render inside()}</button>
    {/if}
  {/each}
</div>

<style>
  .tabs {
    position: relative;
    display: flex;
    gap: var(--wa-space-3xs);
    width: max-content;
    max-width: 100%;
    padding: var(--wa-space-3xs);
    border-radius: var(--uf-radius-tray);
    background: var(--uf-tray);
    overflow-x: auto;
    scrollbar-width: none;
  }
  a,
  button {
    display: flex;
    flex: none;
    align-items: center;
    gap: var(--uf-space-sm);
    height: 28px;
    min-height: 0;
    margin: 0;
    padding: 0 var(--wa-space-s);
    border: none;
    border-radius: calc(var(--uf-radius-tray) - var(--wa-space-3xs));
    background: none;
    color: var(--wa-color-text-quiet);
    font: inherit;
    font-size: var(--wa-font-size-s);
    font-weight: var(--wa-font-weight-semibold);
    line-height: 1;
    text-decoration: none;
    white-space: nowrap;
    cursor: pointer;
  }
  /* As wide as there is room, each as the others. */
  .wide {
    width: 100%;
  }
  .wide :is(a, button) {
    flex: 1;
    justify-content: center;
    height: var(--uf-control);
  }
  .small :is(a, button) {
    height: 24px;
    padding-inline: var(--uf-space-sm);
    font-size: var(--wa-font-size-xs);
  }
  a:hover,
  button:hover {
    color: var(--wa-color-text-normal);
  }
  .on {
    background: var(--uf-card);
    color: var(--wa-color-text-normal);
    box-shadow: var(--uf-shadow-tab);
  }
  .waiting {
    padding: var(--wa-space-3xs) var(--wa-space-xs);
    border-radius: var(--uf-radius-chip);
    background: var(--uf-waiting-fill);
    color: var(--uf-waiting-text);
    font-size: var(--wa-font-size-2xs);
    font-variant-numeric: tabular-nums;
  }
  .count {
    color: var(--wa-color-text-quiet);
    font-size: var(--wa-font-size-xs);
    font-variant-numeric: tabular-nums;
  }
</style>
