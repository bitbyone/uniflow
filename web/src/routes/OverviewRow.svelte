<script lang="ts">
  // A line of the overview: who, where, what, and when.
  import { createQuery } from '@tanstack/svelte-query'
  import type { Snippet } from 'svelte'
  import { q } from '#lib/queries.ts'
  import Avatar from '#lib/ui/Avatar.svelte'

  let { persona, icon, name = '', where, href, at, children }: {
    // Who it is: a persona, or a thing by its icon and name.
    persona?: string
    icon?: string
    name?: string
    where: string
    href?: string
    at?: string
    children: Snippet
  } = $props()

  const personas = createQuery(() => q.personas())
  const who = $derived(personas.data?.find((p) => p.name === persona))
</script>

<li>
  {#if icon}<span class="tile"><wa-icon name={icon}></wa-icon></span>{:else}<Avatar icon={who?.icon} face={who?.face} person={!who} />{/if}
  <div class="body">
    <div class="head">
      <span class="title"><b>{name || who?.display_name || persona}</b>{' '}{#if href}<a class="quiet" {href}>{where}</a>{:else}<span class="quiet">{where}</span>{/if}</span>
      {#if at}<span class="quiet tiny when"><wa-relative-time date={at} sync></wa-relative-time></span>{/if}
    </div>
    {@render children()}
  </div>
</li>

<style>
  li {
    display: flex;
    align-items: flex-start;
    gap: var(--wa-space-s);
    margin: 0;
    padding: var(--wa-space-s) var(--uf-card-pad);
    border-top: 1px solid var(--uf-line);
  }
  .body {
    display: grid;
    flex: 1;
    gap: var(--wa-space-2xs);
    min-width: 0;
  }
  .head {
    display: flex;
    align-items: baseline;
    gap: var(--wa-space-s);
    min-width: 0;
  }
  .title {
    flex: 1;
    min-width: 0;
    overflow-wrap: anywhere;
  }
  .title b {
    margin-inline-end: var(--wa-space-2xs);
    font-weight: var(--wa-font-weight-semibold);
  }
  .when {
    flex: none;
  }
  .tile {
    display: grid;
    flex: none;
    place-items: center;
    width: var(--uf-avatar);
    height: var(--uf-avatar);
    border-radius: var(--uf-radius-chip);
    background: var(--uf-sunken);
    color: var(--wa-color-text-quiet);
    font-size: var(--uf-icon-s);
  }
</style>
