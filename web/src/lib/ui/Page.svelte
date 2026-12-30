<script lang="ts">
  // The frame of every page: where it is, its name with what one can do,
  // its tabs, and its body.
  import type { Snippet } from 'svelte'
  import { prefs } from '#lib/prefs.svelte.ts'
  import IconButton from './IconButton.svelte'
  import { menu, phone } from './menu.svelte.ts'
  import Search from './Search.svelte'
  import Tabs, { type Tab } from './Tabs.svelte'

  let { title, name = title, picture, subtitle, crumbs = [], tabs, tab, ontab, tabbed = false, actions, children }: {
    title: string
    // What the path to it says, when shorter.
    name?: string
    // Beside the title.
    picture?: Snippet
    subtitle?: string | Snippet
    // The pages above this one.
    crumbs?: { label: string; href: string }[]
    tabs?: Tab[]
    tab?: string
    ontab?: (value: string) => void
    // The subtitle and the actions are the tab's, not the whole's: they are
    // under the tabs, which stay in their place from one to another.
    tabbed?: boolean
    actions?: Snippet
    children: Snippet
  } = $props()
</script>

<svelte:head><title>{name} · uniflow</title></svelte:head>

<nav class="crumbs">
  {#if prefs.menu === 'hidden' && !phone.current}<IconButton icon="bars" label="Open the menu" onclick={() => (menu.open = true)} />{/if}
  {#each crumbs as c (c.href)}
    <a href={c.href} class="cut">{c.label}</a><wa-icon name="chevron-right"></wa-icon>
  {/each}
  <b class="cut">{name}</b>
  <Search />
</nav>

{#snippet about()}
  {#if typeof subtitle === 'string'}
    <p class="subtitle">{subtitle}</p>
  {:else if subtitle}
    <div class="subtitle row tight">{@render subtitle()}</div>
  {/if}
{/snippet}
{#snippet doing()}
  {#if actions}<div class="row tight actions">{@render actions()}</div>{/if}
{/snippet}

<header class="head">
  {@render picture?.()}
  <div class="grow">
    <h1 title={title}>{title}</h1>
    {#if !tabbed}{@render about()}{/if}
  </div>
  {#if !tabbed}{@render doing()}{/if}
</header>

{#if tabs}<div class="tabs"><Tabs {tabs} value={tab} onpick={ontab} /></div>{/if}
{#if tabbed}<div class="head under"><div class="grow">{@render about()}</div>{@render doing()}</div>{/if}

<div class="stack body">{@render children()}</div>

<style>
  .crumbs {
    display: flex;
    align-items: center;
    gap: var(--uf-space-sm);
    height: 48px;
    padding: 0 var(--uf-page-pad);
    color: var(--wa-color-text-quiet);
    font-size: var(--wa-font-size-s);
  }
  .crumbs a {
    color: inherit;
  }
  .crumbs b {
    font-weight: var(--wa-font-weight-semibold);
    color: var(--wa-color-text-normal);
  }
  .crumbs wa-icon {
    flex: none;
    font-size: 9px;
    opacity: 0.6;
  }
  .head {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-s) var(--wa-space-m);
    padding: var(--wa-space-2xs) var(--uf-page-pad) 0;
  }
  .head > .grow {
    flex: 1 1 15rem;
  }
  .under {
    padding-top: var(--wa-space-s);
  }
  /* On a row of their own too they are at the right, where the thumb is. */
  .actions {
    justify-content: flex-end;
    margin-inline-start: auto;
  }
  /* A thread's title may be all its first message said. */
  h1 {
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
    overflow-wrap: anywhere;
  }
  .subtitle {
    margin-top: var(--wa-space-3xs);
    color: var(--wa-color-text-quiet);
    font-size: var(--wa-font-size-s);
  }
  .tabs {
    padding: var(--wa-space-s) var(--uf-page-pad) 0;
  }
  .body {
    padding: var(--wa-space-m) var(--uf-page-pad) var(--uf-page-pad);
  }
  /* A phone's bar on top already says where one is and searches. */
  @media (max-width: 700px) {
    .crumbs {
      height: auto;
      padding-top: var(--uf-page-pad);
      padding-bottom: var(--wa-space-2xs);
    }
  }
</style>
