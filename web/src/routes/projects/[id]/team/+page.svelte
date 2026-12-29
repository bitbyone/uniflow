<script lang="ts">
  // A project's team: which personas work in its threads, and which leads.
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { checked } from '#lib/dom.ts'
  import { money } from '#lib/format.ts'
  import PersonaCard from '#lib/persona/PersonaCard.svelte'
  import { offered, unoffered } from '#lib/offers.ts'
  import { fitting } from '#lib/project.ts'
  import { q } from '#lib/queries.ts'
  import ErrorNote from '#lib/ui/ErrorNote.svelte'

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
  {#if project.room}
    <p class="quiet small">
      The lead answers what is said to uniflow here, unless it names another of these agents (<code>product: …</code>), and
      may bring them in. Company agents are made under <a href="/company/personas">Company</a>.
    </p>
  {:else}
  <p class="quiet small">
    The lead takes each thread, unless its first message names another of the team (<code>reviewer: …</code>), and
    hands parts of it to the team. Each works on a branch of its own. Personas themselves are edited under
    <a href="/company/personas">Company</a>.
  </p>
  {/if}

  <div class="cards">
    {#each fitting(project, personas.data ?? []) as p (p.name)}
      {@const isLead = p.name === lead}
      {@const isMember = isLead || team.includes(p.name)}
      {@const spent = spentBy(p.name)}
      <PersonaCard persona={p} lead={isLead} quiet={!isMember} problems={unoffered(p, offers)}>
        {#snippet note()}{#if spent}{spent.runs} {spent.runs === 1 ? 'run' : 'runs'} here · {money(spent.cost, spent.currency)}{/if}{/snippet}
        <div class="row tight end">
          <wa-checkbox size="s" checked={isMember} disabled={isLead} onchange={(e: Event) => onTeam(p.name, checked(e))}>{project.room ? 'In the room' : 'On the team'}</wa-checkbox>
          <span class="grow"></span>
          {#if !isLead}<wa-button size="s" appearance="plain" onclick={() => makeLead(p.name)}>Make lead</wa-button>{/if}
          {#if project.persona === p.name || project.team?.includes(p.name)}
            <a class="more small" href="/projects/{data.id}/team/{encodeURIComponent(p.name)}">Blocks ›</a>
          {/if}
        </div>
      </PersonaCard>
    {/each}
  </div>

  <ErrorNote error={save.error} />
  {#if changed || save.isPending}
    <div class="savebar">
      <span class="quiet small">Unsaved changes to the team</span>
      <span class="grow"></span>
      <wa-button onclick={() => { lead = project.persona; team = [...(project.team ?? [])] }}>Undo</wa-button>
      <wa-button variant="brand" loading={save.isPending} onclick={() => save.mutate()}>Save team</wa-button>
    </div>
  {/if}
{/if}

<style>
  .end {
    flex-wrap: nowrap;
    white-space: nowrap;
  }
  /* What it can do there takes no more of the line than its words. */
  .end wa-button {
    margin-block: calc(-1 * var(--wa-space-2xs));
  }
</style>
