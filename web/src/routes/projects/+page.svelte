<script lang="ts">
  // The projects, each a card leading into its own space; a new one starts
  // with what it needs to run and is set up there.
  import { goto } from '$app/navigation'
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { onClosed, value } from '#lib/dom.ts'
  import { emoji } from '#lib/format.ts'
  import { envStatus, members } from '#lib/project.ts'
  import { q } from '#lib/queries.ts'
  import type { Project } from '#lib/types.ts'

  const projects = createQuery(() => q.projects())
  const personas = createQuery(() => q.personas())
  const workers = createQuery(() => q.workers())
  const tasks = createQuery(() => q.tasks())
  // The envs runs can go to: those the workers' machines have with
  // uniflow's kit.
  const envs = $derived(
    [...new Set((workers.data ?? []).filter((w) => w.approved).flatMap((w) => (w.status.machine?.envs ?? []).filter((e) => e.kit).map((e) => e.name)))].sort(),
  )
  const active = (id: number) => (tasks.data ?? []).filter((t) => t.project_id === id && ['QUEUED', 'RUNNING', 'WAITING_HUMAN'].includes(t.state))

  let creating = $state<Project | null>(null)
  const create = createMutation(() => ({
    mutationFn: (p: Project) => api.saveProject(p),
    onSuccess: (p) => {
      creating = null
      void goto(`/projects/${p.id}/settings`)
    },
  }))

  function startNew() {
    create.reset()
    creating = { id: 0, name: '', slack_channel: '', repos: [], env: envs[0] ?? '', persona: personas.data?.[0]?.name ?? '', team: [], flows: [], default_flow: '' }
  }

  function submit(e: SubmitEvent) {
    e.preventDefault()
    if (creating) create.mutate(creating)
  }
</script>

<div class="page-title">
  <h1>Projects</h1>
  <wa-button size="s" variant="brand" onclick={startNew}><wa-icon slot="start" name="plus"></wa-icon> New project</wa-button>
</div>

{#if projects.data?.length === 0}
  <div class="panel"><p class="quiet">No projects. A project is a Slack channel, the repositories its tasks work on, and the team that works on them.</p></div>
{/if}

<div class="grid">
  {#each projects.data ?? [] as p (p.id)}
    {@const env = envStatus(workers.data ?? [], p.env)}
    {@const now = active(p.id)}
    {@const waiting = now.filter((t) => t.state === 'WAITING_HUMAN').length}
    <a class="card" href="/projects/{p.id}">
      <div class="row">
        <wa-icon name="folder-open"></wa-icon>
        <b class="name">{p.name}</b>
        <span class="grow"></span>
        {#if waiting}<wa-badge variant="warning" pill>{waiting} waiting</wa-badge>{/if}
        {#if now.length - waiting}<wa-badge variant="brand" appearance="outlined" pill>{now.length - waiting} at work</wa-badge>{/if}
      </div>
      <div class="row quiet small">
        <span><wa-icon name="server"></wa-icon> {p.env}</span>
        <wa-badge variant={env.ok ? 'success' : 'warning'} appearance="outlined" pill>{env.ok ? 'ready' : 'not ready'}</wa-badge>
        <span><wa-icon name="slack"></wa-icon> {p.slack_channel || 'no channel'}</span>
        <span><wa-icon name="code-branch"></wa-icon> {(p.repos ?? []).length} repos</span>
      </div>
      <div class="team">
        {#each members(p, personas.data ?? []) as m (m.name)}
          <span class="member" class:lead={m.lead} title={m.lead ? 'lead' : ''}>{emoji(m.persona?.icon ?? '')} {m.persona?.display_name ?? m.name}</span>
        {/each}
      </div>
    </a>
  {/each}
</div>

<wa-dialog label="New project" open={!!creating} onwa-after-hide={onClosed(() => (creating = null))} style="--width: 32rem">
  {#if creating}
    <form class="stack" onsubmit={submit}>
      <wa-input label="Name" required value={creating.name} oninput={(e: Event) => creating && (creating.name = value(e))}></wa-input>
      <wa-select label="Env" required value={creating.env} onchange={(e: Event) => creating && (creating.env = value(e))}
        hint={envs.length ? 'a unibox env with uniflow’s kit, on a worker' : 'no worker has an env with uniflow’s kit yet; see Workers'}>
        {#each envs as env (env)}<wa-option value={env}>{env}</wa-option>{/each}
      </wa-select>
      <wa-select label="Lead" value={creating.persona} onchange={(e: Event) => creating && (creating.persona = value(e))}>
        {#each personas.data ?? [] as p (p.name)}<wa-option value={p.name}>{p.display_name}</wa-option>{/each}
      </wa-select>
      <p class="quiet">Its Slack channel, repositories and team are set up in its space next.</p>
      {#if create.error}<wa-callout variant="danger" size="s">{create.error.message}</wa-callout>{/if}
      <div class="row">
        <span class="grow"></span>
        <wa-button onclick={() => (creating = null)}>Cancel</wa-button>
        <wa-button variant="brand" type="submit" loading={create.isPending}>Create</wa-button>
      </div>
    </form>
  {/if}
</wa-dialog>

<style>
  .grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(24rem, 100%), 1fr));
    gap: var(--wa-space-m);
  }
  .card {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-xs);
    padding: var(--wa-space-m);
    background: var(--wa-color-surface-default);
    border: 1px solid var(--wa-color-surface-border);
    border-radius: var(--wa-border-radius-l);
    color: inherit;
    text-decoration: none;
  }
  .card:hover {
    border-color: var(--wa-color-brand-border-normal);
  }
  .row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-xs) var(--wa-space-s);
  }
  .grow {
    flex: 1;
  }
  .name {
    font-size: var(--wa-font-size-l);
  }
  .small {
    font-size: var(--wa-font-size-s);
  }
  .team {
    display: flex;
    flex-wrap: wrap;
    gap: var(--wa-space-2xs);
  }
  .member {
    padding: var(--wa-space-3xs) var(--wa-space-xs);
    border-radius: var(--wa-border-radius-pill);
    background: var(--wa-color-neutral-fill-quiet);
    font-size: var(--wa-font-size-s);
  }
  .member.lead {
    background: var(--wa-color-brand-fill-quiet);
    font-weight: var(--wa-font-weight-semibold);
  }
  .stack {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-s);
  }
  .stack p {
    margin: 0;
  }
</style>
