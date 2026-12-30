<script lang="ts">
  // The app's own navigation: the project one is in and its pages, then
  // what all projects share, and who works. It is beside the page whole or
  // as icons, or hidden; then, and on a phone, it opens over the page and
  // goes by itself.
  import { onMount } from 'svelte'
  import { goto } from '$app/navigation'
  import { page } from '$app/state'
  import { createQuery } from '@tanstack/svelte-query'
  import { envStatus, onlyProjects } from '#lib/project.ts'
  import { prefs, setMenu, setProject, setTheme, toggleDevtools, type Menu, type Theme } from '#lib/prefs.svelte.ts'
  import { q } from '#lib/queries.ts'
  import { waiting as waitsForYou } from '#lib/waiting.ts'
  import Lens from '#lib/ui/Lens.svelte'
  import IconButton from '#lib/ui/IconButton.svelte'
  import Logo from '#lib/ui/Logo.svelte'
  import { isOver, menu, phone, swipes } from '#lib/ui/menu.svelte.ts'

  const over = $derived(isOver())
  const rail = $derived(!over && prefs.menu === 'icons')
  const close = () => (menu.open = false)
  const smaller = () => setMenu(prefs.menu === 'full' ? 'icons' : 'hidden')
  function keep(m: Menu) {
    setMenu(m)
    close()
  }
  onMount(() => swipes(smaller))

  // Safari takes a filter of one's own behind an element and draws nothing.
  const chromium = navigator.userAgent.includes('Chrome/')
  let barWidth = $state(0)
  let barHeight = $state(0)

  const projects = createQuery(() => q.projects())
  const workers = createQuery(() => q.workers())
  const threads = createQuery(() => q.threads())
  const plans = createQuery(() => q.plans())
  const personas = createQuery(() => q.personas())
  const now = createQuery(() => q.now())

  const list = $derived(onlyProjects(projects.data))
  // A room is a page of the company's.
  const room = $derived(!!page.data.room)
  const project = $derived(list.find((p) => p.id === prefs.project))
  const env = $derived(project ? envStatus(workers.data ?? [], project.env) : undefined)
  const online = $derived((workers.data ?? []).filter((w) => w.approved && w.status?.online))
  const waiting = $derived((threads.data ?? []).filter((t) => t.state === 'WAITING_HUMAN' && (!project || t.project_id === project.id)).length)
  const proposed = $derived((plans.data ?? []).filter((p) => p.state === 'proposed').length)
  const unapproved = $derived((workers.data ?? []).filter((w) => !w.approved).length)

  interface Item {
    href: string
    label: string
    icon: string
    // How many things there wait for the person.
    count?: number
    // Whether the page at path is one of its own.
    has?: (path: string) => boolean
  }

  const overview = $derived<Item>({
    href: '/', label: 'Overview', icon: 'gauge', has: (p) => p === '/',
    count: waitsForYou(now.data, plans.data, workers.data, personas.data, projects.data).count,
  })
  const work = $derived<Item[]>([overview, ...<Item[]>(
    project
      ? [
          { href: `/projects/${project.id}`, label: 'Project', icon: 'folder', has: (p) => under(p, `/projects/${project.id}`) && !under(p, `/projects/${project.id}/threads`) },
          { href: `/projects/${project.id}/threads`, label: 'Threads', icon: 'message', count: waiting, has: (p) => under(p, `/projects/${project.id}/threads`) || under(p, '/threads') },
          { href: '/plans', label: 'Plans', icon: 'clipboard-list', count: proposed },
        ]
      : [
          { href: '/threads', label: 'Threads', icon: 'message', count: waiting },
          { href: '/plans', label: 'Plans', icon: 'clipboard-list', count: proposed },
        ]
  )])
  const shared = $derived<Item[]>([
    { href: '/projects', label: 'Projects', icon: 'cubes', has: (p) => p === '/projects' },
    { href: '/company', label: 'Company', icon: 'building', has: (p) => under(p, '/company') || room },
    { href: '/workers', label: 'Workers', icon: 'server', count: unapproved },
    { href: '/settings', label: 'Settings', icon: 'gear' },
  ])

  const under = (path: string, href: string) => path === href || path.startsWith(`${href}/`)
  const on = (i: Item) => (i.has ? i.has(page.url.pathname) : under(page.url.pathname, i.href))

  function pick(e: CustomEvent<{ item: { value: string } }>) {
    const id = Number(e.detail.item.value)
    setProject(id)
    close()
    void goto(id ? `/projects/${id}` : '/threads')
  }

  const menus: [Menu, string, string][] = [['full', 'Whole menu', 'bars'], ['icons', 'Only its icons', 'ellipsis'], ['hidden', 'Hidden menu', 'eye-slash']]
  const themes: [Theme, string, string][] = [['system', 'As the system', 'circle-half-stroke'], ['light', 'Light', 'sun'], ['dark', 'Dark', 'moon']]
  function setting(e: CustomEvent<{ item: { value: string } }>) {
    const v = e.detail.item.value
    if (v === 'devtools') toggleDevtools()
    else if (menus.some(([m]) => m === v)) keep(v as Menu)
    else setTheme(v as Theme)
  }
</script>

<svelte:window onkeydown={(e) => e.key === 'Escape' && close()} />

{#snippet item(i: Item)}
  <a href={i.href} class="item" class:on={on(i)} aria-current={on(i) ? 'page' : undefined} title={rail ? i.label : undefined} onclick={close}>
    <wa-icon name={i.icon}></wa-icon><span class="word">{i.label}</span>{#if i.count}<span class="count">{i.count}</span>{/if}
  </a>
{/snippet}

{#if menu.open}<button type="button" class="shade" aria-label="Close the menu" onclick={close}></button>{/if}

<aside data-menu class={{ over, rail, open: menu.open }}>
  <div class="head">
    <a class="logo" href="/" onclick={close}><Logo /></a>
    {#if rail}<IconButton icon="bars" label="Open the menu" onclick={() => (menu.open = true)} />
    {:else if !over}<IconButton icon="chevron-left" label="Only the menu's icons" onclick={smaller} />
    {:else if !phone.current}<IconButton icon="thumbtack" label="Keep the menu open" onclick={() => keep('full')} />{/if}
  </div>

  <wa-dropdown class="projects" onwa-select={pick}>
    <button type="button" slot="trigger" class="switch" title={rail ? (project?.name ?? 'All projects') : undefined}>
      <span class="mark"><wa-icon name={project ? 'folder' : 'cubes'}></wa-icon></span>
      <span class="grow word">
        <b class="cut">{project?.name ?? 'All projects'}</b>
        <small class="cut">{project && env ? `${project.env} · ${env.ok ? env.online.join(', ') : 'not ready'}` : list.length === 1 ? 'one project' : `${list.length} projects`}</small>
      </span>
      <wa-icon name="chevron-down"></wa-icon>
    </button>
    {#each list as p (p.id)}
      <wa-dropdown-item value={String(p.id)}><wa-icon slot="icon" name={p.id === project?.id ? 'check' : 'folder'}></wa-icon>{p.name}</wa-dropdown-item>
    {/each}
    <wa-divider></wa-divider>
    <wa-dropdown-item value="0"><wa-icon slot="icon" name={project ? 'cubes' : 'check'}></wa-icon>All projects</wa-dropdown-item>
  </wa-dropdown>

  <nav>
    {#each work as i (i.href)}{@render item(i)}{/each}
    <span class="section"><span class="word">All projects</span></span>
    {#each shared as i (i.href)}{@render item(i)}{/each}
  </nav>

  <div class="foot">
    <span class={['dot', { online: online.length }]}></span>
    <span class="grow word">
      <b class="cut">{online.length ? online.map((w) => w.id).join(', ') : 'No worker'}</b>
      <small class="cut">{online.length ? `online · ${online.reduce((n, w) => n + (w.status.running?.length ?? 0), 0)} at work` : 'nothing runs until one is online'}</small>
    </span>
    <wa-dropdown placement="top-end" onwa-select={setting}>
      <wa-button slot="trigger" size="s" appearance="plain"><wa-icon name="ellipsis" label="Theme and more"></wa-icon></wa-button>
      {#each themes as [t, label, icon] (t)}
        <wa-dropdown-item value={t}><wa-icon slot="icon" name={prefs.theme === t ? 'check' : icon}></wa-icon>{label}</wa-dropdown-item>
      {/each}
      <wa-divider></wa-divider>
      {#if !phone.current}
        {#each menus as [m, label, icon] (m)}
          <wa-dropdown-item value={m}><wa-icon slot="icon" name={prefs.menu === m ? 'check' : icon}></wa-icon>{label}</wa-dropdown-item>
        {/each}
        <wa-divider></wa-divider>
      {/if}
      <wa-dropdown-item value="devtools"><wa-icon slot="icon" name={prefs.devtools ? 'check' : 'bug'}></wa-icon>Query devtools</wa-dropdown-item>
    </wa-dropdown>
    {#if rail}<IconButton icon="chevron-left" label="Hide the menu" onclick={smaller} />{/if}
  </div>
</aside>

{#if chromium}<Lens id="tabbar-lens" width={barWidth} height={barHeight} />{/if}
<div class="tabbar" bind:clientWidth={barWidth} bind:clientHeight={barHeight} style:backdrop-filter={chromium && barWidth ? 'blur(4px) saturate(1.5) url(#tabbar-lens)' : undefined}>
  {#each work as i (i.href)}
    <a href={i.href} class:on={on(i) && !menu.open} onclick={close}><wa-icon name={i.icon}></wa-icon>{i.label}{#if i.count}<span class="count">{i.count}</span>{/if}</a>
  {/each}
  <button type="button" class:on={menu.open} onclick={() => (menu.open = !menu.open)}><wa-icon name="bars"></wa-icon>Menu</button>
</div>

<style>
  aside {
    position: sticky;
    top: 0;
    /* Over the page's melting top. */
    z-index: 20;
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-3xs);
    width: var(--uf-sidebar-width);
    height: 100dvh;
    padding: calc(var(--wa-space-s) + env(safe-area-inset-top)) var(--wa-space-s) calc(var(--wa-space-s) + env(safe-area-inset-bottom));
    overflow-x: hidden;
    transition: width 0.2s;
    overflow-y: auto;
    scrollbar-width: none;
  }
  button {
    min-height: 0;
    margin: 0;
    border: none;
    font: inherit;
    line-height: inherit;
    text-align: start;
    cursor: pointer;
  }
  b {
    display: block;
    font-weight: var(--wa-font-weight-heading);
    font-size: var(--wa-font-size-s);
  }
  small {
    display: block;
    color: var(--wa-color-text-quiet);
    font-size: var(--wa-font-size-xs);
    font-weight: var(--wa-font-weight-normal);
  }
  .head {
    display: flex;
    flex: none;
    align-items: center;
    justify-content: space-between;
    gap: var(--wa-space-2xs);
    margin-bottom: var(--wa-space-s);
  }
  .logo {
    display: flex;
    flex: none;
    align-items: center;
    height: 36px;
    padding: 0 var(--uf-space-sm);
    color: var(--wa-color-text-normal);
  }
  .mark {
    display: grid;
    flex: none;
    place-items: center;
    width: 26px;
    height: 26px;
    border-radius: 7px;
    background: var(--uf-active-fill);
    color: var(--uf-active-text);
    font-size: var(--uf-icon-s);
  }
  .projects {
    display: block;
    margin-bottom: var(--uf-space-sm);
  }
  .switch {
    display: flex;
    align-items: center;
    gap: var(--wa-space-s);
    width: calc(var(--uf-sidebar-width) - 24px);
    height: auto;
    padding: var(--uf-space-sm);
    border-radius: var(--uf-radius-card);
    background: var(--uf-card);
    box-shadow: var(--uf-shadow-card);
    color: var(--wa-color-text-normal);
    white-space: normal;
  }
  .switch > wa-icon {
    color: var(--wa-color-text-quiet);
    font-size: var(--uf-icon-s);
  }
  nav {
    display: flex;
    flex: 1;
    flex-direction: column;
    gap: var(--wa-space-3xs);
  }
  .section {
    padding: var(--wa-space-m) var(--wa-space-s) var(--wa-space-2xs);
    color: var(--wa-color-text-quiet);
    font-size: var(--wa-font-size-xs);
    font-weight: var(--wa-font-weight-semibold);
  }
  .item {
    display: flex;
    flex: none;
    align-items: center;
    gap: var(--wa-space-s);
    height: var(--uf-nav-item);
    padding: 0 var(--wa-space-s);
    border-radius: var(--uf-radius-control);
    color: var(--uf-nav-text);
    font-size: var(--wa-font-size-s);
    font-weight: var(--wa-font-weight-semibold);
    text-decoration: none;
  }
  .item wa-icon {
    width: 16px;
    font-size: 14px;
  }
  .item:hover {
    color: var(--wa-color-text-normal);
  }
  .item.on {
    background: var(--uf-card);
    box-shadow: var(--uf-shadow-card);
    color: var(--uf-active-text);
  }
  .count {
    min-width: 18px;
    margin-inline-start: auto;
    padding: 0 var(--wa-space-2xs);
    border-radius: 9px;
    background: var(--uf-waiting-fill);
    color: var(--uf-waiting-text);
    font-size: var(--wa-font-size-2xs);
    line-height: 18px;
    text-align: center;
  }
  .foot {
    display: flex;
    flex: none;
    align-items: center;
    gap: var(--wa-space-s);
    padding: var(--uf-space-sm) 0 0 var(--wa-space-s);
  }
  .dot {
    flex: none;
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: var(--uf-idle-dot);
  }
  .dot.online {
    background: var(--uf-done-dot);
  }
  .tabbar {
    display: none;
  }

  /* Only the icons: the words are there for who does not see them. */
  .rail {
    width: var(--uf-sidebar-rail);

    .word {
      position: absolute;
      width: 1px;
      height: 1px;
      overflow: hidden;
      clip-path: inset(50%);
      white-space: nowrap;
    }
    .head,
    .foot {
      flex-direction: column;
    }
    .foot {
      padding-inline: 0;
    }
    .logo {
      width: var(--uf-logo);
      padding: 0;
      overflow: hidden;
    }
    /* Its tile, without the name. */
    .logo :global(svg) {
      flex: none;
      max-width: none;
    }
    .switch {
      justify-content: center;
      width: 100%;
      padding: var(--wa-space-2xs);
    }
    .switch > wa-icon {
      display: none;
    }
    .section {
      margin: var(--uf-space-sm) var(--wa-space-2xs);
      padding: 0;
      border-top: 1px solid var(--uf-line);
    }
    .item {
      position: relative;
      justify-content: center;
      height: 36px;
      padding: 0;
    }
    .count {
      position: absolute;
      top: 0;
      right: 0;
      min-width: 14px;
      line-height: 14px;
    }
  }

  /* Over the page. */
  .over {
    position: fixed;
    inset: 0 auto 0 0;
    z-index: 30;
    width: calc(var(--uf-sidebar-width) + 24px);
    background: var(--uf-panel);
    box-shadow: var(--uf-shadow-pop);
    transform: translateX(-110%);
    visibility: hidden;
    transition: width 0.2s, transform 0.2s, visibility 0.2s;

    &.open {
      transform: none;
      visibility: visible;
    }
    .switch {
      width: var(--uf-sidebar-width);
    }
    .item {
      height: 40px;
    }
  }
  .shade {
    position: fixed;
    inset: 0;
    z-index: 25;
    height: auto;
    border-radius: 0;
    background: var(--uf-scrim);
  }

  /* A phone: the work's pages in reach of a thumb, the rest behind Menu. */
  @media (max-width: 700px) {
    aside {
      padding-bottom: calc(var(--uf-tabbar) + var(--wa-space-s) + env(safe-area-inset-bottom));
    }
    .tabbar {
      position: fixed;
      inset: auto 0 0;
      z-index: 40;
      display: flex;
      height: calc(var(--uf-tabbar) + env(safe-area-inset-bottom));
      padding: 0 var(--wa-space-xs) env(safe-area-inset-bottom);
      /* The page shows through, less towards the bottom: Android's strip
         under it is one solid colour, theme_color in manifest.json.
         Its top and its sides are darker, as the edge of a glass. */
      background:
        linear-gradient(var(--uf-glass-edge), transparent 45%),
        radial-gradient(28% 100% at 0% 0%, var(--uf-glass-edge), transparent),
        radial-gradient(28% 100% at 100% 0%, var(--uf-glass-edge), transparent),
        linear-gradient(color-mix(in oklab, var(--uf-card) 30%, transparent), color-mix(in oklab, var(--uf-card) 55%, transparent) 70%, var(--uf-card));
      /* Where there is no lens. */
      -webkit-backdrop-filter: blur(7px) saturate(1.5);
      backdrop-filter: blur(7px) saturate(1.5);
      box-shadow: var(--uf-shadow-panel);
    }
    .tabbar > * {
      position: relative;
      display: flex;
      flex: 1;
      flex-direction: column;
      align-items: center;
      justify-content: center;
      gap: var(--wa-space-2xs);
      height: auto;
      padding: 0;
      background: none;
      color: var(--uf-nav-text);
      font-size: var(--wa-font-size-2xs);
      font-weight: var(--wa-font-weight-semibold);
      text-decoration: none;
    }
    .tabbar .on {
      color: var(--uf-active-text);
    }
    .tabbar wa-icon {
      font-size: 17px;
    }
    .tabbar .count {
      position: absolute;
      top: 5px;
      left: calc(50% + 6px);
      margin: 0;
    }
  }
</style>
