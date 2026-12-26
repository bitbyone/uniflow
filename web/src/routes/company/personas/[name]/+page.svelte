<script lang="ts">
  // A persona's own blocks, which it gets in every project, after the
  // company's.
  import { createQuery } from '@tanstack/svelte-query'
  import Editor from '#lib/blocks/Editor.svelte'
  import PersonaDialog from '#lib/persona/PersonaDialog.svelte'
  import { q } from '#lib/queries.ts'
  import Avatar from '#lib/ui/Avatar.svelte'
  import Card from '#lib/ui/Card.svelte'
  import Page from '#lib/ui/Page.svelte'

  let { data } = $props()

  const personas = createQuery(() => q.personas())
  const persona = $derived(personas.data?.find((p) => p.name === data.name))
  let editing = $state(false)
</script>

{#if persona}
  <Page title={persona.display_name} crumbs={[{ label: 'Company', href: '/company' }, { label: 'Personas', href: '/company/personas' }]}>
    {#snippet picture()}<Avatar large icon={persona.icon} face={persona.face} />{/snippet}
    {#snippet subtitle()}
      <span>{persona.description || 'No description.'}</span>
      <span class="tag">{persona.agent}</span><span class="tag">{persona.model || 'default model'}</span>{#if persona.effort}<span class="tag">{persona.effort}</span>{/if}
    {/snippet}
    {#snippet actions()}<wa-button onclick={() => (editing = true)}><wa-icon slot="start" name="pen"></wa-icon> Edit persona</wa-button>{/snippet}
    {#key data.name}<Editor persona={data.name} />{/key}
  </Page>
  {#if editing}<PersonaDialog {persona} onclose={() => (editing = false)} />{/if}
{:else if personas.isSuccess}
  <Page title="No such persona"><Card>There is no persona {data.name}. <a href="/company/personas">All personas</a></Card></Page>
{/if}
