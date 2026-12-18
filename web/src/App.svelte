<script lang="ts">
  import { route } from './lib/router.svelte'
  import Tasks from './pages/Tasks.svelte'
  import Task from './pages/Task.svelte'
  import Workers from './pages/Workers.svelte'
  import Projects from './pages/Projects.svelte'
  import Personas from './pages/Personas.svelte'
  import Settings from './pages/Settings.svelte'

  const nav = [
    ['tasks', 'Tasks'],
    ['workers', 'Workers'],
    ['projects', 'Projects'],
    ['personas', 'Personas'],
    ['settings', 'Settings'],
  ]
</script>

<header>
  <a class="brand" href="#/tasks">uniflow</a>
  <nav>
    {#each nav as [page, label]}
      <a href="#/{page}" class:active={route.page === page}>{label}</a>
    {/each}
  </nav>
</header>

<main>
  {#if route.page === 'tasks' && route.id}
    {#key route.id}<Task id={Number(route.id)} />{/key}
  {:else if route.page === 'workers'}
    <Workers />
  {:else if route.page === 'projects'}
    <Projects />
  {:else if route.page === 'personas'}
    <Personas />
  {:else if route.page === 'settings'}
    <Settings />
  {:else}
    <Tasks />
  {/if}
</main>

<style>
  header {
    display: flex; align-items: center; gap: 24px; padding: 0 16px; height: 52px;
    background: var(--panel); border-bottom: 1px solid var(--border); position: sticky; top: 0; z-index: 1;
  }
  .brand { font-weight: 700; font-size: 16px; color: var(--text); letter-spacing: 0.2px; }
  nav { display: flex; gap: 4px; overflow-x: auto; }
  nav a { color: var(--muted); padding: 6px 10px; border-radius: 6px; white-space: nowrap; }
  nav a:hover { text-decoration: none; color: var(--text); }
  nav a.active { color: var(--text); background: var(--panel-2); }
  main { max-width: 1200px; margin: 0 auto; padding: 20px 16px 48px; }
</style>
