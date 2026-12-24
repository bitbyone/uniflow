<script lang="ts">
  // A project's space: its name and how it stands, and its own pages.
  import { page } from '$app/state'
  import { createQuery } from '@tanstack/svelte-query'
  import { envStatus } from '#lib/project.ts'
  import { q } from '#lib/queries.ts'

  let { data, children } = $props()

  const projects = createQuery(() => q.projects())
  const workers = createQuery(() => q.workers())
  const project = $derived(projects.data?.find((p) => p.id === data.id))
  const env = $derived(project ? envStatus(workers.data ?? [], project.env) : undefined)

  const base = $derived(`/projects/${data.id}`)
  const tabs = $derived([
    [base, 'Overview', 'gauge'],
    [`${base}/tasks`, 'Tasks', 'list-check'],
    [`${base}/team`, 'Team', 'users'],
    [`${base}/knowledge`, 'Knowledge', 'book'],
    [`${base}/flows`, 'Flows', 'code-branch'],
    [`${base}/settings`, 'Settings', 'gear'],
  ])
  const current = (href: string) => (href === base ? page.url.pathname === base : page.url.pathname.startsWith(href))
</script>

{#if project}
  <div class="head">
    <wa-button size="s" appearance="plain" href="/projects"><wa-icon name="arrow-left" label="Projects"></wa-icon></wa-button>
    <h1>{project.name}</h1>
    <span class="facts">
      {#if env}
        <span class="fact"><wa-icon name="server"></wa-icon> {project.env}
          <wa-badge variant={env.ok ? 'success' : 'warning'} appearance="outlined" pill>{env.ok ? 'ready' : 'not ready'}</wa-badge>
          <span class="quiet">{env.text}</span></span>
      {/if}
      <span class="fact quiet"><wa-icon name="slack"></wa-icon> {project.slack_channel || 'no Slack channel'}</span>
    </span>
  </div>
  <nav class="tabs">
    {#each tabs as [href, label, icon] (href)}
      <a {href} class:active={current(href)}><wa-icon name={icon}></wa-icon> {label}</a>
    {/each}
  </nav>
  {@render children()}
{:else if projects.isSuccess}
  <div class="panel">
    <p>There is no project {data.id}. <a href="/projects">All projects</a></p>
  </div>
{/if}

<style>
  .head {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-xs) var(--wa-space-m);
    margin-bottom: var(--wa-space-s);
  }
  h1 {
    margin: 0;
    font-size: var(--wa-font-size-xl);
  }
  .facts {
    display: flex;
    flex-wrap: wrap;
    gap: var(--wa-space-2xs) var(--wa-space-m);
    font-size: var(--wa-font-size-s);
  }
  .fact {
    display: inline-flex;
    align-items: center;
    gap: var(--wa-space-2xs);
  }
  .tabs {
    display: flex;
    gap: var(--wa-space-2xs);
    margin-bottom: var(--wa-space-m);
    border-bottom: 1px solid var(--wa-color-surface-border);
    overflow-x: auto;
  }
  .tabs a {
    display: flex;
    align-items: center;
    gap: var(--wa-space-xs);
    padding: var(--wa-space-xs) var(--wa-space-s);
    color: var(--wa-color-text-quiet);
    text-decoration: none;
    white-space: nowrap;
    border-bottom: 2px solid transparent;
    margin-bottom: -1px;
  }
  .tabs a:hover {
    color: var(--wa-color-text-normal);
  }
  /* A phone: the words alone, so that every tab fits. */
  @media (max-width: 700px) {
    .tabs a {
      padding-inline: var(--wa-space-xs);
    }
    .tabs wa-icon {
      display: none;
    }
  }
  .tabs a.active {
    color: var(--wa-color-text-normal);
    border-bottom-color: var(--wa-color-brand-border-loud);
    font-weight: var(--wa-font-weight-semibold);
  }
</style>
