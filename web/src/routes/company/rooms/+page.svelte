<script lang="ts">
  // The rooms: channels outside the projects, where company agents answer.
  import { goto } from '$app/navigation'
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { companyTabs } from '#lib/blocks/company.ts'
  import { value } from '#lib/dom.ts'
  import { envNames, members, onlyRooms } from '#lib/project.ts'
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
  const rooms = $derived(onlyRooms(projects.data))
  const agents = $derived((personas.data ?? []).filter((p) => p.company))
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
    creating = { id: 0, name: '', slack_channel: '', repos: [], env: envs[0] ?? '', persona: agents[0]?.name ?? '', team: [], flows: [], default_flow: '', room: true }
  }
</script>

<Page title="Company" name="Rooms" subtitle="Slack channels outside the projects, where company agents answer when they are mentioned" tabs={companyTabs}>
  {#snippet actions()}<wa-button variant="brand" disabled={!agents.length} onclick={startNew}><wa-icon slot="start" name="plus"></wa-icon> New room</wa-button>{/snippet}

  {#if projects.isSuccess && !rooms.length}
    <Card><Empty icon="comments">
      {#if agents.length}No rooms yet. Make one for a channel such as #all-hands.{:else}Rooms are led by company agents: <a href="/company/personas">make one</a> first.{/if}
    </Empty></Card>
  {/if}

  <div class="cards">
    {#each rooms as r (r.id)}
      {@const who = members(r, personas.data ?? [])}
      <Card title={r.name} href="/projects/{r.id}">
        <div class="stack tight">
          <span class="quiet small"><wa-icon name="slack"></wa-icon> {r.slack_channel || 'no channel yet'}</span>
          <div class="row tight">
            {#each who as m (m.name)}<Avatar small icon={m.persona?.icon} face={m.persona?.face} title={m.persona?.display_name ?? m.name} />{/each}
            <span class="quiet small cut grow">{who.map((m) => m.persona?.display_name ?? m.name).join(', ')}</span>
          </div>
        </div>
      </Card>
    {/each}
  </div>
</Page>

{#if creating}
  <Dialog title="New room" size="s" bind:open onclose={() => (creating = null)} onsubmit={() => creating && create.mutate(creating)} label="Create" busy={create.isPending} error={create.error}>
    <wa-input label="Name" required placeholder="all-hands" value={creating.name} oninput={(e: Event) => creating && (creating.name = value(e))}></wa-input>
    <wa-select label="Env" required value={creating.env} onchange={(e: Event) => creating && (creating.env = value(e))} hint="where its agents run">
      {#each envs as env (env)}<wa-option value={env}>{env}</wa-option>{/each}
    </wa-select>
    <wa-select label="Lead" value={creating.persona} onchange={(e: Event) => creating && (creating.persona = value(e))}>
      {#each agents as p (p.name)}<wa-option value={p.name}>{p.display_name}</wa-option>{/each}
    </wa-select>
    <p class="quiet small">Its Slack channel and other agents are set up in its space next.</p>
  </Dialog>
{/if}
