<script lang="ts">
  // The projects, each a card leading into its own space; a new one starts
  // with what it needs to run and is set up there.
  import { goto } from '$app/navigation'
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { value } from '#lib/dom.ts'
  import { envNames, onlyProjects } from '#lib/project.ts'
  import ProjectCard from '#lib/projects/ProjectCard.svelte'
  import { q } from '#lib/queries.ts'
  import type { Project } from '#lib/types.ts'
  import Avatar from '#lib/ui/Avatar.svelte'
  import Card from '#lib/ui/Card.svelte'
  import Dialog from '#lib/ui/Dialog.svelte'
  import Empty from '#lib/ui/Empty.svelte'
  import Page from '#lib/ui/Page.svelte'

  const projects = createQuery(() => q.projects())
  const personas = createQuery(() => q.personas())
  const workers = createQuery(() => q.workers())
  const list = $derived(onlyProjects(projects.data))
  const team = $derived((personas.data ?? []).filter((p) => !p.company))
  const envs = $derived(envNames(workers.data ?? []))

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
    {#each list as p (p.id)}<ProjectCard project={p} />{/each}
  </div>
</Page>

{#if creating}
  <Dialog title="New project" size="s" bind:open fresh onclose={() => (creating = null)} onsubmit={() => creating && create.mutate(creating)} label="Create" busy={create.isPending} error={create.error}>
    <wa-input label="Name" required value={creating.name} oninput={(e: Event) => creating && (creating.name = value(e))}></wa-input>
    <wa-select label="Env" required value={creating.env} onchange={(e: Event) => creating && (creating.env = value(e))}
      hint={envs.length ? 'a unibox env with uniflow’s kit, on a worker' : 'no worker has an env with uniflow’s kit yet; see Workers'}>
      {#each envs as env (env)}<wa-option value={env}>{env}</wa-option>{/each}
    </wa-select>
    <wa-select label="Lead" value={creating.persona} onchange={(e: Event) => creating && (creating.persona = value(e))}>
      {#each team as p (p.name)}<wa-option value={p.name}><Avatar tiny slot="start" icon={p.icon} face={p.face} />{p.display_name}</wa-option>{/each}
    </wa-select>
    <p class="quiet small">Its Slack channel, repositories and team are set up in its space next.</p>
  </Dialog>
{/if}
