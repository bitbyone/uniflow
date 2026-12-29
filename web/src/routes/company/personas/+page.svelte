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
  import Actions from '#lib/ui/Actions.svelte'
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

<Page title="Company" name="Personas" subtitle="Who works on tasks: each an agent with a role of its own" tabs={companyTabs} tabbed>
  {#snippet actions()}
    <Actions actions={[
      { label: 'New persona', icon: 'plus', brand: true, onclick: () => (editing = {}) },
      { label: 'New company agent', icon: 'plus', onclick: () => (editing = { company: true }) },
    ]} />
  {/snippet}

  {#each kinds as k (k.title)}
  <section class="stack">
  <div><h2>{k.title}</h2><p class="quiet small">{k.about}</p></div>
  <div class="cards">
    {#each k.of as p (p.name)}
      <PersonaCard persona={p} problems={problems(p)} href={href(p)}>
        {#snippet actions()}<IconButton icon="pen" label="Edit" onclick={() => (editing = { persona: p })} />{/snippet}
      </PersonaCard>
    {:else}
      <p class="quiet small">None yet.</p>
    {/each}
  </div>
  </section>
  {/each}
</Page>

{#if editing}
  <PersonaDialog persona={editing.persona} company={editing.company} onsaved={(p) => !editing?.persona && goto(href(p))} onclose={() => (editing = null)} />
{/if}

<style>
  section + section {
    margin-top: var(--uf-gap);
  }
</style>
