<script lang="ts">
  // A project's flows: which its threads run by default, and each to edit.
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { read } from '#lib/flow.ts'
  import { q } from '#lib/queries.ts'
  import Card from '#lib/ui/Card.svelte'
  import ErrorNote from '#lib/ui/ErrorNote.svelte'
  import IconButton from '#lib/ui/IconButton.svelte'

  let { data } = $props()

  const projects = createQuery(() => q.projects())
  const project = $derived(projects.data?.find((p) => p.id === data.id))
  const flows = $derived((project?.flows ?? []).map((f) => ({ ...f, def: read(f.source).def })))

  const setDefault = createMutation(() => ({
    mutationFn: (name: string) => api.saveProject({ ...project!, default_flow: name }),
  }))
</script>

{#snippet choice(name: string)}
  {@const chosen = project?.default_flow === name}
  {#if chosen}
    <span class="tag brand">Default</span>
  {:else}
    <wa-button size="s" appearance="plain" loading={setDefault.isPending && setDefault.variables === name} onclick={() => setDefault.mutate(name)}>Make default</wa-button>
  {/if}
{/snippet}

{#if project}
  <div class="row intro">
    <p class="quiet small grow">
      A flow sets how a thread goes, step by step: which persona does what, where each outcome leads, how often a step may loop.
      A thread runs the default flow, or the one its first message names (<code>flow:review …</code>); one that names a persona
      (<code>architect: …</code>) is led freely by it.
    </p>
    <wa-button href="/projects/{data.id}/flows/new"><wa-icon slot="start" name="plus"></wa-icon> New flow</wa-button>
  </div>
  <ErrorNote error={setDefault.error} />

  <div class="cards">
    <Card title="Free">
      <div class="stack tight">
        <p class="quiet small">The lead, {project.persona}, decides whom to bring in and when.</p>
        <div class="row tight end">{@render choice('')}</div>
      </div>
    </Card>
    {#each flows as f (f.name)}
      {@const href = `/projects/${data.id}/flows/${encodeURIComponent(f.name)}`}
      <Card>
        {#snippet head()}<h2><a class="name" {href}>{f.name}</a></h2>{/snippet}
        {#snippet actions()}<IconButton icon="pen" label="Edit {f.name}" {href} />{/snippet}
        <div class="stack tight">
          <p class="quiet small">{f.def?.description || 'No description.'}</p>
          <div class="row tight">
            <span class="quiet small">{Object.keys(f.def?.steps ?? {}).length} steps · starts at {f.def?.start ?? '?'}</span>
            <span class="grow"></span>
            {@render choice(f.name)}
          </div>
        </div>
      </Card>
    {/each}
  </div>
{/if}

<style>
  /* Its words end where the card's do. */
  wa-button[appearance='plain'] {
    margin-inline-end: calc(-1 * var(--uf-space-sm));
  }
  .end {
    justify-content: flex-end;
  }
  @media (max-width: 700px) {
    .intro > .grow {
      flex-basis: 100%;
    }
    .intro {
      justify-content: flex-end;
    }
  }
</style>
