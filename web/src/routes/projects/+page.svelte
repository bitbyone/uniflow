<script lang="ts">
  // The projects, each a card leading into its own space; a new one starts
  // with what it needs to run and is set up there.
  import { goto } from '$app/navigation'
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { value } from '#lib/dom.ts'
  import { envNames, envStatus, members, onlyProjects } from '#lib/project.ts'
  import { q } from '#lib/queries.ts'
  import type { Project } from '#lib/types.ts'
  import Avatar from '#lib/ui/Avatar.svelte'
  import Card from '#lib/ui/Card.svelte'
  import Dialog from '#lib/ui/Dialog.svelte'
  import Empty from '#lib/ui/Empty.svelte'
  import Page from '#lib/ui/Page.svelte'
  import State from '#lib/ui/State.svelte'

  const projects = createQuery(() => q.projects())
  const personas = createQuery(() => q.personas())
  const workers = createQuery(() => q.workers())
  const tasks = createQuery(() => q.tasks())
  const list = $derived(onlyProjects(projects.data))
  const team = $derived((personas.data ?? []).filter((p) => !p.company))
  const envs = $derived(envNames(workers.data ?? []))
  const active = (id: number) => (tasks.data ?? []).filter((t) => t.project_id === id && ['QUEUED', 'RUNNING', 'WAITING_HUMAN'].includes(t.state))

  let creating = $state<Project | null>(null)
  let open = $state(false)
  const create = createMutation(() => ({
    mutationFn: (p: Project) => api.saveProject(p),
    onSuccess: (p) => {
      open = false
      void goto(`/projects/${p.id}/settings`)
    },
  }))

  function startNew() {
    create.reset()
    open = true
    creating = { id: 0, name: '', slack_channel: '', repos: [], env: envs[0] ?? '', persona: team[0]?.name ?? '', team: [], flows: [], default_flow: '', room: false }
  }
</script>

<Page title="Projects" subtitle="A Slack channel, the repositories its tasks work on, and the team that works on them">
  {#snippet actions()}<wa-button variant="brand" onclick={startNew}><wa-icon slot="start" name="plus"></wa-icon> New project</wa-button>{/snippet}

  {#if projects.isSuccess && !list.length}
    <Card><Empty>No projects yet.</Empty></Card>
  {/if}

  <div class="cards">
    {#each list as p (p.id)}
      {@const env = envStatus(workers.data ?? [], p.env)}
      {@const now = active(p.id)}
      {@const waiting = now.filter((t) => t.state === 'WAITING_HUMAN').length}
      <Card title={p.name} href="/projects/{p.id}">
        {#snippet actions()}
          {#if waiting}<State tone="waiting" label="{waiting} waiting" />{/if}
          {#if now.length - waiting}<State tone="active" label="{now.length - waiting} at work" />{/if}
        {/snippet}
        <div class="stack tight">
          <div class="row tight quiet small">
            <State tone={env.ok ? 'done' : 'waiting'} label="{p.env} {env.ok ? 'ready' : 'not ready'}" />
            <span><wa-icon name="slack"></wa-icon> {p.slack_channel || 'no channel'}</span>
            <span><wa-icon name="code-branch"></wa-icon> {(p.repos ?? []).length} repos</span>
          </div>
          <div class="row tight">
            {#each members(p, personas.data ?? []) as m (m.name)}
              <Avatar small icon={m.persona?.icon} face={m.persona?.face} title={m.persona?.display_name ?? m.name} />
            {/each}
            <span class="quiet small cut grow">{members(p, personas.data ?? []).map((m) => m.persona?.display_name ?? m.name).join(', ')}</span>
          </div>
        </div>
      </Card>
    {/each}
  </div>
</Page>

{#if creating}
  <Dialog title="New project" size="s" bind:open onclose={() => (creating = null)} onsubmit={() => creating && create.mutate(creating)} label="Create" busy={create.isPending} error={create.error}>
    <wa-input label="Name" required value={creating.name} oninput={(e: Event) => creating && (creating.name = value(e))}></wa-input>
    <wa-select label="Env" required value={creating.env} onchange={(e: Event) => creating && (creating.env = value(e))}
      hint={envs.length ? 'a unibox env with uniflow’s kit, on a worker' : 'no worker has an env with uniflow’s kit yet; see Workers'}>
      {#each envs as env (env)}<wa-option value={env}>{env}</wa-option>{/each}
    </wa-select>
    <wa-select label="Lead" value={creating.persona} onchange={(e: Event) => creating && (creating.persona = value(e))}>
      {#each team as p (p.name)}<wa-option value={p.name}>{p.display_name}</wa-option>{/each}
    </wa-select>
    <p class="quiet small">Its Slack channel, repositories and team are set up in its space next.</p>
  </Dialog>
{/if}
