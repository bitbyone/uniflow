<script lang="ts">
  // What an agent does now, with the steps of its start while it starts.
  import { createQuery } from '@tanstack/svelte-query'
  import { doing, held, steps } from '#lib/atwork.ts'
  import { q } from '#lib/queries.ts'
  import type { AtWork } from '#lib/types.ts'
  import Doing from './Doing.svelte'

  let { work }: { work: AtWork } = $props()

  const projects = createQuery(() => q.projects())
  const personas = createQuery(() => q.personas())
  const project = $derived(projects.data?.find((p) => p.id === work.project_id))
  const start = $derived(steps(work, project))
</script>

<Doing text={doing(work, project, personas.data ?? [])} from={work.since} usually={work.usually} tone={held(work) ? 'waits' : 'going'} />
{#if start}
  <ol class="tiny quiet">
    {#each start.names as name, i (name)}<li class={{ was: i < start.at, on: i === start.at }} aria-current={i === start.at ? 'step' : undefined}>{name}</li>{/each}
  </ol>
{/if}

<style>
  ol {
    display: grid;
    grid-auto-flow: column;
    grid-auto-columns: minmax(0, 1fr);
    gap: var(--wa-space-2xs);
    margin: var(--wa-space-xs) 0 0;
    padding: 0;
    list-style: none;
  }
  li {
    display: grid;
    gap: var(--wa-space-3xs);
    margin: 0;
  }
  li::before {
    content: '';
    height: 4px;
    border-radius: 2px;
    background: var(--uf-line);
  }
  .was::before {
    background: var(--uf-done-dot);
  }
  .on::before {
    background: var(--uf-active-dot);
  }
  .on {
    color: var(--wa-color-text-normal);
  }
</style>
