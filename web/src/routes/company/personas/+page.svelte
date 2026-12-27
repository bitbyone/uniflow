<script lang="ts">
  // The personas: who works on tasks, each an agent with a role of its own.
  // One opens to its blocks.
  import { goto } from '$app/navigation'
  import { createQuery } from '@tanstack/svelte-query'
  import { companyTabs } from '#lib/blocks/company.ts'
  import { offered, unoffered } from '#lib/offers.ts'
  import PersonaCard from '#lib/persona/PersonaCard.svelte'
  import PersonaDialog from '#lib/persona/PersonaDialog.svelte'
  import { q } from '#lib/queries.ts'
  import type { Persona } from '#lib/types.ts'
  import IconButton from '#lib/ui/IconButton.svelte'
  import Page from '#lib/ui/Page.svelte'

  const personas = createQuery(() => q.personas())
  const workers = createQuery(() => q.workers())
  const offers = $derived(offered(workers.data ?? []))
  const problems = (p: Persona) => unoffered(p, offers).map((problem) => `${problem}: runs take the agent's default`)
  let editing = $state<{ persona?: Persona; company?: boolean } | null>(null)
  const kinds = $derived([
    { title: 'In projects', about: 'Work on the tasks of the projects they are on the team of.', company: false },
    { title: 'For the company', about: 'Answer in rooms, see every project, hand work out and plan uniflow; never on a project\'s team.', company: true },
  ].map((k) => ({ ...k, of: (personas.data ?? []).filter((p) => p.company === k.company) })))
  const href = (p: Persona) => `/company/personas/${encodeURIComponent(p.name)}`
</script>

<Page title="Company" name="Personas" subtitle="Who works on tasks: each an agent with a role of its own" tabs={companyTabs}>
  {#snippet actions()}
    <wa-button onclick={() => (editing = { company: true })}><wa-icon slot="start" name="plus"></wa-icon> New company agent</wa-button>
    <wa-button variant="brand" onclick={() => (editing = {})}><wa-icon slot="start" name="plus"></wa-icon> New persona</wa-button>
  {/snippet}

  {#each kinds as k (k.title)}
  <div><h2>{k.title}</h2><p class="quiet small">{k.about}</p></div>
  <div class="cards">
    {#each k.of as p (p.name)}
      <PersonaCard persona={p} problems={problems(p)}>
        {#snippet actions()}<IconButton icon="pen" label="Edit" onclick={() => (editing = { persona: p })} />{/snippet}
        {#snippet note()}{#if p.updated_at}updated <wa-relative-time date={p.updated_at} sync></wa-relative-time>{/if}{/snippet}
        <div class="row tight"><wa-button size="s" href={href(p)}><wa-icon slot="start" name="layer-group"></wa-icon> What it is told</wa-button></div>
      </PersonaCard>
    {:else}
      <p class="quiet small">None yet.</p>
    {/each}
  </div>
  {/each}
</Page>

{#if editing}
  <PersonaDialog persona={editing.persona} company={editing.company} onsaved={(p) => !editing?.persona && goto(href(p))} onclose={() => (editing = null)} />
{/if}
