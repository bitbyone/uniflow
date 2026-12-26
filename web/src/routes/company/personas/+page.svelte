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
  let editing = $state<{ persona?: Persona } | null>(null)
  const href = (p: Persona) => `/company/personas/${encodeURIComponent(p.name)}`
</script>

<Page title="Company" name="Personas" subtitle="Who works on tasks: each an agent with a role of its own" tabs={companyTabs}>
  {#snippet actions()}<wa-button variant="brand" onclick={() => (editing = {})}><wa-icon slot="start" name="plus"></wa-icon> New persona</wa-button>{/snippet}

  <div class="cards">
    {#each personas.data ?? [] as p (p.name)}
      <PersonaCard persona={p} problems={problems(p)}>
        {#snippet actions()}<IconButton icon="pen" label="Edit" onclick={() => (editing = { persona: p })} />{/snippet}
        {#snippet note()}{#if p.updated_at}updated <wa-relative-time date={p.updated_at} sync></wa-relative-time>{/if}{/snippet}
        <div class="row tight"><wa-button size="s" href={href(p)}><wa-icon slot="start" name="layer-group"></wa-icon> What it is told</wa-button></div>
      </PersonaCard>
    {/each}
  </div>
</Page>

{#if editing}
  <PersonaDialog persona={editing.persona} onsaved={(p) => !editing?.persona && goto(href(p))} onclose={() => (editing = null)} />
{/if}
