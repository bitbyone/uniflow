<script lang="ts">
  // Tasks as rows, wherever they are listed; on a phone each is a card of
  // two or three lines.
  import { createQuery } from '@tanstack/svelte-query'
  import { emoji } from '#lib/format.ts'
  import { q } from '#lib/queries.ts'
  import type { Task } from '#lib/types.ts'
  import State from './State.svelte'

  let { tasks, project = false, short = false }: {
    tasks: Task[]
    // Says each one's project.
    project?: boolean
    // Leaves out who leads it and where it is.
    short?: boolean
  } = $props()

  const personas = createQuery(() => q.personas())
  const projects = createQuery(() => q.projects())
  // Where each is, when any says.
  const status = $derived(!short && tasks.some((t) => t.status_text))
  const persona = (name: string) => personas.data?.find((p) => p.name === name)
  const projectName = (id: number) => projects.data?.find((p) => p.id === id)?.name ?? `#${id}`
</script>

<table>
  <thead>
    <tr>
      <th>#</th><th>Task</th>
      {#if project}<th>Project</th>{/if}
      {#if !short}<th>Led by</th>{/if}
      <th>State</th>
      {#if status}<th class="status">Status</th>{/if}
      <th class="updated">Updated</th>
    </tr>
  </thead>
  <tbody>
    {#each tasks as t (t.id)}
      <tr>
        <td class="id quiet num">{t.id}</td>
        <td class="title"><a class="name" href="/tasks/{t.id}">{t.title}</a></td>
        {#if project}<td class="project quiet">{projectName(t.project_id)}</td>{/if}
        {#if !short}<td class="lead">{#if t.lead}<span class="emoji">{emoji(persona(t.lead)?.icon ?? '')}</span> {persona(t.lead)?.display_name ?? t.lead}{/if}</td>{/if}
        <td class="state"><State state={t.state} /></td>
        {#if status}<td class="status quiet">{t.status_text}</td>{/if}
        <td class="updated quiet"><wa-relative-time date={t.updated_at} sync></wa-relative-time></td>
      </tr>
    {/each}
  </tbody>
</table>

<style>
  table {
    table-layout: fixed;
  }
  tbody tr {
    position: relative;
  }
  th,
  td {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  th:first-child {
    width: 52px;
  }
  /* The whole row opens the task. */
  .title a::after {
    content: '';
    position: absolute;
    inset: 0;
  }
  .title a:hover {
    text-decoration: none;
  }
  th {
    width: 110px;
  }
  th:nth-child(2) {
    width: auto;
  }
  th.status {
    width: 24%;
  }
  th.updated {
    width: 118px;
  }
  .updated {
    text-align: end;
  }
  @media (max-width: 700px) {
    thead {
      display: none;
    }
    tr {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      gap: var(--wa-space-2xs) var(--wa-space-s);
      padding: var(--wa-space-s) var(--uf-card-pad);
      border-top: 1px solid var(--uf-line);
    }
    td,
    td:first-child,
    td:last-child {
      height: auto;
      padding: 0;
      border: none;
    }
    .id,
    .status:empty {
      display: none;
    }
    .title {
      flex: 1 1 100%;
      display: -webkit-box;
      -webkit-line-clamp: 2;
      line-clamp: 2;
      -webkit-box-orient: vertical;
      white-space: normal;
      font-size: var(--wa-font-size-m);
    }
    .state {
      order: 1;
    }
    .project,
    .lead {
      order: 2;
    }
    .updated {
      order: 3;
      width: auto;
      margin-inline-start: auto;
      font-size: var(--wa-font-size-xs);
    }
    .status {
      order: 4;
      flex: 1 1 100%;
      font-size: var(--wa-font-size-xs);
    }
  }
</style>
