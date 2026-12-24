<script lang="ts">
  // A project's team: which personas work on its tasks, and which leads.
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { checked } from '#lib/dom.ts'
  import { emoji, money } from '#lib/format.ts'
  import { offered, unoffered } from '#lib/offers.ts'
  import { q } from '#lib/queries.ts'

  let { data } = $props()

  const projects = createQuery(() => q.projects())
  const personas = createQuery(() => q.personas())
  const workers = createQuery(() => q.workers())
  const overview = createQuery(() => q.projectOverview(data.id))
  const project = $derived(projects.data?.find((p) => p.id === data.id))
  const offers = $derived(offered(workers.data ?? []))

  // The team being edited, until saved.
  let lead = $state('')
  let team = $state<string[]>([])
  let loaded = 0
  $effect(() => {
    if (project && loaded !== project.id) {
      loaded = project.id
      lead = project.persona
      team = [...(project.team ?? [])]
    }
  })
  const changed = $derived(!!project && (lead !== project.persona || team.join() !== (project.team ?? []).join()))

  const save = createMutation(() => ({
    mutationFn: () => api.saveProject({ ...project!, persona: lead, team: team.filter((t) => t !== lead) }),
  }))

  function makeLead(name: string) {
    team = [...team.filter((t) => t !== name), ...(lead && lead !== name ? [lead] : [])]
    lead = name
  }
  function onTeam(name: string, on: boolean) {
    team = on ? [...team.filter((t) => t !== name), name] : team.filter((t) => t !== name)
  }
  const spentBy = (name: string) => overview.data?.by_persona.find((p) => p.persona === name)
</script>

{#if project}
  <p class="quiet intro">
    The lead takes each task, unless its first message names another of the team (<code>reviewer: …</code>), and
    hands parts of it to the team. Each works on a branch of its own. Personas themselves are edited under
    <a href="/personas">Personas</a>.
  </p>

  <div class="grid">
    {#each personas.data ?? [] as p (p.name)}
      {@const isLead = p.name === lead}
      {@const onTeam_ = isLead || team.includes(p.name)}
      {@const problems = unoffered(p, offers)}
      {@const spent = spentBy(p.name)}
      <wa-card class:member={onTeam_}>
        <div slot="header" class="row">
          <span class="avatar">{emoji(p.icon)}</span>
          <b>{p.display_name}</b>
          <span class="quiet">{p.name}</span>
          <span class="grow"></span>
          {#if isLead}<wa-tag size="s" variant="brand"><wa-icon name="crown"></wa-icon> lead</wa-tag>{/if}
        </div>
        <p class="quiet desc">{p.description || 'No description.'}</p>
        <div class="row tags">
          <wa-tag size="s">{p.agent}</wa-tag>
          <wa-tag size="s">{p.model || 'default model'}</wa-tag>
          {#if p.effort}<wa-tag size="s">{p.effort}</wa-tag>{/if}
          {#if spent}<span class="quiet">{spent.runs} runs here · {money(spent.cost, spent.currency)}</span>{/if}
        </div>
        {#each problems as problem (problem)}
          <wa-callout size="s" variant="warning"><wa-icon slot="icon" name="triangle-exclamation"></wa-icon>{problem}</wa-callout>
        {/each}
        <div slot="footer" class="row">
          <wa-checkbox checked={onTeam_} disabled={isLead} onchange={(e: Event) => onTeam(p.name, checked(e))}>On the team</wa-checkbox>
          <span class="grow"></span>
          {#if project.persona === p.name || project.team?.includes(p.name)}
            <wa-button size="s" href="/projects/{data.id}/team/{encodeURIComponent(p.name)}"><wa-icon slot="start" name="eye"></wa-icon> What it gets</wa-button>
          {/if}
          {#if !isLead}<wa-button size="s" appearance="plain" onclick={() => makeLead(p.name)}><wa-icon slot="start" name="crown"></wa-icon> Make lead</wa-button>{/if}
        </div>
      </wa-card>
    {/each}
  </div>

  <div class="bar" class:shown={changed || save.isPending}>
    {#if save.error}<wa-callout variant="danger" size="s">{save.error.message}</wa-callout>{/if}
    <span class="quiet">Unsaved changes to the team</span>
    <span class="grow"></span>
    <wa-button size="s" onclick={() => { lead = project.persona; team = [...(project.team ?? [])] }}>Undo</wa-button>
    <wa-button size="s" variant="brand" loading={save.isPending} onclick={() => save.mutate()}>Save team</wa-button>
  </div>
{/if}

<style>
  .intro {
    margin: 0 0 var(--wa-space-m);
  }
  .grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(22rem, 100%), 1fr));
    gap: var(--wa-space-m);
  }
  wa-card:not(.member) {
    opacity: 0.75;
  }
  wa-card.member {
    --border-color: var(--wa-color-brand-border-normal);
  }
  .row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-xs);
  }
  .grow {
    flex: 1;
  }
  .avatar {
    font-size: var(--wa-font-size-l);
  }
  .desc {
    margin: 0 0 var(--wa-space-xs);
  }
  .tags {
    font-size: var(--wa-font-size-s);
    margin-bottom: var(--wa-space-xs);
  }
  .bar {
    position: sticky;
    bottom: var(--wa-space-m);
    display: none;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-xs);
    margin-top: var(--wa-space-m);
    padding: var(--wa-space-s) var(--wa-space-m);
    background: var(--wa-color-surface-raised);
    border: 1px solid var(--wa-color-surface-border);
    border-radius: var(--wa-border-radius-l);
    box-shadow: var(--wa-shadow-m);
  }
  .bar.shown {
    display: flex;
  }
  @media (max-width: 700px) {
    .bar {
      bottom: calc(4.5rem + env(safe-area-inset-bottom));
    }
  }
</style>
