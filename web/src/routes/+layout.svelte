<script lang="ts">
  import '../app.css'
  import '#lib/webawesome.ts'
  import { onMount, type Component } from 'svelte'
  import { page } from '$app/state'
  import { QueryClientProvider } from '@tanstack/svelte-query'
  import { connectLive } from '#lib/live.ts'
  import { applyTheme, prefs, setTheme, toggleDevtools, type Theme } from '#lib/prefs.svelte.ts'
  import { queryClient } from '#lib/queries.ts'

  let { children } = $props()

  const nav = [
    ['/tasks', 'Tasks', 'list-check'],
    ['/workers', 'Workers', 'server'],
    ['/projects', 'Projects', 'folder-open'],
    ['/personas', 'Personas', 'robot'],
    ['/knowledge', 'Knowledge', 'book'],
    ['/plans', 'Plans', 'clipboard-list'],
    ['/settings', 'Settings', 'gear'],
  ]
  const themes: Theme[] = ['system', 'light', 'dark']
  const themeIcon: Record<Theme, string> = { system: 'circle-half-stroke', light: 'sun', dark: 'moon' }

  onMount(() => {
    applyTheme()
    return connectLive()
  })

  // The devtools load only when turned on.
  let Devtools = $state<Component | null>(null)
  $effect(() => {
    if (prefs.devtools && !Devtools) {
      void import('@tanstack/svelte-query-devtools/production').then((m) => (Devtools = m.SvelteQueryDevtools as Component))
    }
  })

  const nextTheme = () => setTheme(themes[(themes.indexOf(prefs.theme) + 1) % themes.length])
</script>

<QueryClientProvider client={queryClient}>
  <header>
    <a class="brand" href="/tasks"><wa-icon name="industry"></wa-icon> uniflow</a>
    <nav>
      {#each nav as [href, label, icon]}
        <a {href} class:active={page.url.pathname.startsWith(href)}><wa-icon name={icon}></wa-icon><span>{label}</span></a>
      {/each}
    </nav>
    <span class="grow"></span>
    <wa-button id="theme" size="s" appearance="plain" onclick={nextTheme}>
      <wa-icon name={themeIcon[prefs.theme]} label="Theme"></wa-icon>
    </wa-button>
    <wa-tooltip for="theme">Theme: {prefs.theme}</wa-tooltip>
    <wa-button id="devtools" size="s" appearance={prefs.devtools ? 'filled' : 'plain'} onclick={toggleDevtools}>
      <wa-icon name="bug" label="Query devtools"></wa-icon>
    </wa-button>
    <wa-tooltip for="devtools">Query devtools {prefs.devtools ? 'on' : 'off'}</wa-tooltip>
  </header>

  <main>{@render children()}</main>

  {#if prefs.devtools && Devtools}<Devtools buttonPosition="bottom-left" />{/if}
</QueryClientProvider>

<style>
  header {
    position: sticky;
    top: 0;
    z-index: 10;
    display: flex;
    align-items: center;
    gap: var(--wa-space-l);
    height: 3rem;
    padding: 0 var(--wa-space-m);
    background: var(--wa-color-surface-default);
    border-bottom: 1px solid var(--wa-color-surface-border);
  }
  .brand {
    display: flex;
    align-items: center;
    gap: var(--wa-space-xs);
    font-weight: var(--wa-font-weight-bold);
    color: var(--wa-color-brand-on-quiet);
    text-decoration: none;
  }
  nav {
    display: flex;
    gap: var(--wa-space-2xs);
    overflow-x: auto;
  }
  nav a {
    display: flex;
    align-items: center;
    gap: var(--wa-space-xs);
    padding: var(--wa-space-xs) var(--wa-space-s);
    border-radius: var(--wa-border-radius-m);
    color: var(--wa-color-text-quiet);
    text-decoration: none;
    white-space: nowrap;
  }
  nav a:hover {
    color: var(--wa-color-text-normal);
  }
  nav a.active {
    color: var(--wa-color-text-normal);
    background: var(--wa-color-neutral-fill-quiet);
  }
  .grow {
    flex: 1;
  }
  main {
    max-width: 1600px;
    margin: 0 auto;
    padding: var(--wa-space-m);
  }
  /* A phone: the pages in a tab bar at the bottom, in reach of a thumb. */
  @media (max-width: 700px) {
    header {
      gap: var(--wa-space-s);
      padding-top: env(safe-area-inset-top);
      height: calc(3rem + env(safe-area-inset-top));
    }
    nav {
      position: fixed;
      inset: auto 0 0 0;
      z-index: 10;
      justify-content: space-around;
      gap: 0;
      padding: var(--wa-space-2xs) var(--wa-space-2xs) calc(var(--wa-space-2xs) + env(safe-area-inset-bottom));
      background: var(--wa-color-surface-default);
      border-top: 1px solid var(--wa-color-surface-border);
    }
    nav a {
      flex: 1;
      flex-direction: column;
      gap: 2px;
      padding: var(--wa-space-2xs) 0;
      font-size: var(--wa-font-size-2xs);
    }
    nav a wa-icon {
      font-size: var(--wa-font-size-l);
    }
    main {
      padding: var(--wa-space-s) var(--wa-space-s) calc(4.5rem + env(safe-area-inset-bottom));
    }
  }
</style>
