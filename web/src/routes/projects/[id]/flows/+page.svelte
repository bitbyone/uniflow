<script lang="ts">
  // A project's flows: which its tasks run by default, and each to edit.
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { read } from '#lib/flow.ts'
  import { q } from '#lib/queries.ts'

  let { data } = $props()

  const projects = createQuery(() => q.projects())
  const project = $derived(projects.data?.find((p) => p.id === data.id))
  const flows = $derived((project?.flows ?? []).map((f) => ({ ...f, def: read(f.source).def })))

  const setDefault = createMutation(() => ({
    mutationFn: (name: string) => api.saveProject({ ...project!, default_flow: name }),
  }))
</script>

{#if project}
  <p class="quiet intro">
    A flow sets how a task goes, step by step: which persona does what, where each outcome leads, how often a step may loop.
    A task runs the default flow, or the one its first message names (<code>flow:review …</code>); one that names a persona
    (<code>architect: …</code>) is led freely by it.
  </p>

  <div class="grid">
    <label class="card" class:chosen={!project.default_flow}>
      <div class="row">
        <input type="radio" name="default" checked={!project.default_flow} onchange={() => setDefault.mutate('')} />
        <b>Free</b>
        <span class="grow"></span>
        {#if !project.default_flow}<wa-tag size="s" variant="brand">default</wa-tag>{/if}
      </div>
      <p class="quiet">The lead, {project.persona}, decides whom to bring in and when.</p>
    </label>
    {#each flows as f (f.name)}
      <div class="card" class:chosen={project.default_flow === f.name}>
        <div class="row">
          <input type="radio" name="default" checked={project.default_flow === f.name} onchange={() => setDefault.mutate(f.name)} aria-label="Run {f.name} by default" />
          <a href="/projects/{data.id}/flows/{encodeURIComponent(f.name)}"><b>{f.name}</b></a>
          <span class="grow"></span>
          {#if project.default_flow === f.name}<wa-tag size="s" variant="brand">default</wa-tag>{/if}
        </div>
        <p class="quiet">{f.def?.description || 'No description.'}</p>
        <div class="row quiet small">
          {Object.keys(f.def?.steps ?? {}).length} steps · starts at {f.def?.start ?? '?'}
          <span class="grow"></span>
          <wa-button size="s" appearance="plain" href="/projects/{data.id}/flows/{encodeURIComponent(f.name)}"><wa-icon slot="start" name="pen"></wa-icon> Edit</wa-button>
        </div>
      </div>
    {/each}
    <a class="card new" href="/projects/{data.id}/flows/new"><wa-icon name="plus"></wa-icon> New flow</a>
  </div>
  {#if setDefault.error}<wa-callout variant="danger" size="s">{setDefault.error.message}</wa-callout>{/if}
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
  .card {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-xs);
    padding: var(--wa-space-m);
    background: var(--wa-color-surface-default);
    border: 1px solid var(--wa-color-surface-border);
    border-radius: var(--wa-border-radius-l);
    color: inherit;
  }
  .card.chosen {
    border-color: var(--wa-color-brand-border-normal);
  }
  .card p {
    margin: 0;
  }
  .new {
    align-items: center;
    justify-content: center;
    flex-direction: row;
    text-decoration: none;
    color: var(--wa-color-brand-on-quiet);
    border-style: dashed;
    min-height: 6rem;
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
  .small {
    font-size: var(--wa-font-size-s);
  }
</style>
