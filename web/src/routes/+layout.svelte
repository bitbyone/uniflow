<script lang="ts">
  import '../app.css'
  import '#lib/webawesome.ts'
  import { onMount, type Component } from 'svelte'
  import { beforeNavigate } from '$app/navigation'
  import { page, updated } from '$app/state'
  import { QueryClientProvider } from '@tanstack/svelte-query'
  import { aboveKeyboard } from '#lib/keyboard.ts'
  import { connection } from '#lib/connection.svelte.ts'
  import { clock, since } from '#lib/clock.svelte.ts'
  import { connectLive } from '#lib/live.ts'
  import { applyTheme, prefs, setProject } from '#lib/prefs.svelte.ts'
  import { queryClient } from '#lib/queries.ts'
  import Composer from '#lib/ui/Composer.svelte'
  import { compose, writing, type Field } from '#lib/ui/compose.svelte.ts'
  import Confirm from '#lib/ui/Confirm.svelte'
  import { asking } from '#lib/ui/confirm.svelte.ts'
  import { phone } from '#lib/ui/menu.svelte.ts'
  import Sidebar from '#lib/ui/Sidebar.svelte'

  let { children } = $props()

  onMount(aboveKeyboard)
  onMount(() => {
    applyTheme()
    return connectLive()
  })

  // A new version is taken with the next page: an installed app has no
  // button to reload it.
  beforeNavigate(({ willUnload, to }) => {
    if (updated.current && !willUnload && to?.url) location.href = to.url.href
  })

  // Opening a project's page makes it the one the person is in; a room is
  // no project.
  $effect(() => {
    if (page.route.id?.startsWith('/projects/[id]') && page.data.id && !page.data.room) setProject(page.data.id)
  })

  // A tap into a field, though the page may move under the finger. One on
  // its label or its hint may not focus it.
  let pressed: Field | null = null
  const press = (e: MouseEvent) => (pressed = (e.target as Element).closest<Field>('wa-input, wa-textarea'))
  const tapped = () => void (pressed && pressed === document.activeElement && compose(pressed))

  // The devtools load only when turned on.
  let Devtools = $state<Component | null>(null)
  $effect(() => {
    if (prefs.devtools && !Devtools) {
      void import('@tanstack/svelte-query-devtools/production').then((m) => (Devtools = m.SvelteQueryDevtools as Component))
    }
  })
</script>

<svelte:document onmousedown={press} onclick={tapped} />

<QueryClientProvider client={queryClient}>
  <div class="top"></div>
  <div class={['app', phone.current ? undefined : prefs.menu]}>
    <Sidebar />
    <main>
      {#if connection.lost}<p class="lost small" role="status">Lost the connection to uniflow. What you see is {clock(since(connection.lost))} old; trying again.</p>{/if}
      {@render children()}
    </main>
  </div>
  {#if writing.in}{#key writing.in}<Composer field={writing.in} />{/key}{/if}
  {#if asking.now}{#key asking.now}<Confirm question={asking.now} answer={asking.now.answer} />{/key}{/if}

  {#if prefs.devtools && Devtools}<Devtools buttonPosition="bottom-right" />{/if}
</QueryClientProvider>

<style>
  .app {
    display: grid;
    grid-template-columns: var(--uf-sidebar-width) minmax(0, 1fr);
    align-items: start;
    transition: grid-template-columns 0.2s;
  }
  .app.icons {
    grid-template-columns: var(--uf-sidebar-rail) minmax(0, 1fr);
  }
  .app.hidden {
    grid-template-columns: var(--uf-shell-gap) minmax(0, 1fr);
  }
  main {
    /* Also while the menu is over the page, and not beside it. */
    grid-column: 2;
    min-width: 0;
    min-height: calc(100dvh - var(--uf-sticky-top) - var(--uf-shell-gap));
    margin: var(--uf-sticky-top) var(--uf-shell-gap) var(--uf-shell-gap) 0;
    border-radius: var(--uf-radius-panel);
    background: var(--uf-panel-wash);
    box-shadow: var(--uf-shadow-panel);
  }
  .lost {
    position: sticky;
    top: 0;
    z-index: 20;
    margin: 0;
    padding: var(--wa-space-s) var(--uf-page-pad);
    border-radius: var(--uf-radius-panel) var(--uf-radius-panel) 0 0;
    background: var(--uf-failed-fill);
    color: var(--uf-failed-text);
  }
  /* What scrolls away melts into the system's bar, which is solid, or, where
     the page goes under it, is seen through it as through glass. At the
     page's top there is nothing to melt. */
  .top {
    display: none;
  }
  @supports (animation-timeline: scroll()) {
    @media (max-width: 700px), (pointer: coarse) {
      .top {
        position: fixed;
        inset: 0 0 auto;
        z-index: 19;
        display: block;
        height: calc(env(safe-area-inset-top) + var(--wa-space-xl));
        background: linear-gradient(var(--uf-top), color-mix(in oklab, var(--uf-top) 35%, transparent) calc(env(safe-area-inset-top) + var(--wa-space-s)));
        -webkit-backdrop-filter: blur(7px) saturate(1.5);
        backdrop-filter: blur(7px) saturate(1.5);
        mask-image: linear-gradient(black calc(env(safe-area-inset-top) + var(--wa-space-3xs)), transparent);
        pointer-events: none;
        animation: melt linear both;
        animation-timeline: scroll(root);
        animation-range: 0 40px;
      }
    }
  }
  @keyframes melt {
    from {
      opacity: 0;
    }
  }
  @media (max-width: 700px) {
    .lost {
      top: env(safe-area-inset-top);
      border-radius: 0;
    }
    .app {
      grid-template-columns: minmax(0, 1fr);
    }
    main {
      grid-column: 1;
      min-height: 100dvh;
      margin: 0;
      padding: env(safe-area-inset-top) 0 calc(var(--uf-tabbar) + env(safe-area-inset-bottom));
      border-radius: 0;
      box-shadow: none;
    }
  }
</style>
