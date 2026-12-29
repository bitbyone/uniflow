<script lang="ts">
  // Threads as rows, wherever they are listed; on a phone each is a card of
  // two or three lines.
  import { goto } from '$app/navigation'
  import { createQuery } from '@tanstack/svelte-query'
  import { q } from '#lib/queries.ts'
  import type { Thread } from '#lib/types.ts'
  import Avatar from './Avatar.svelte'
  import State from './State.svelte'

  let { threads, project = false, short = false }: {
    threads: Thread[]
    // Says each one's project.
    project?: boolean
    // Leaves out who leads it and where it is.
    short?: boolean
  } = $props()

  const personas = createQuery(() => q.personas())
  const projects = createQuery(() => q.projects())
  // Where each is, when any says.
  const status = $derived(!short && threads.some((t) => t.status_text))
  const persona = (name: string) => personas.data?.find((p) => p.name === name)
  const projectName = (id: number) => projects.data?.find((p) => p.id === id)?.name ?? `#${id}`

  // The whole row opens the thread. Its link is not stretched over the row:
  // WebKit takes no table row as a place to position in, and would lay it
  // over the page.
  function open(e: MouseEvent, t: Thread) {
    if ((e.target as Element).closest('a') || getSelection()?.toString()) return
    const href = `/threads/${t.id}`
    if (e.metaKey || e.ctrlKey) window.open(href)
    else void goto(href)
  }
</script>

<table>
  <thead>
    <tr>
      <th>#</th><th>Thread</th>
      {#if project}<th>Project</th>{/if}
      {#if !short}<th>Led by</th>{/if}
      <th>State</th>
      {#if status}<th class="status">Status</th>{/if}
      <th class="updated">Updated</th>
    </tr>
  </thead>
  <tbody>
    {#each threads as t (t.id)}
      <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions (its link is for the keyboard) -->
      <tr onclick={(e) => open(e, t)}>
        <td class="id quiet num">{t.id}</td>
        <td class="title"><a class="name" href="/threads/{t.id}">{t.title}</a></td>
        {#if project}<td class="project quiet">{projectName(t.project_id)}</td>{/if}
        {#if !short}<td class="lead">{#if t.lead}{@const p = persona(t.lead)}<span class="who"><Avatar small icon={p?.icon} face={p?.face} /><span class="cut">{p?.display_name ?? t.lead}</span></span>{/if}</td>{/if}
        <td class="state"><State state={t.state} /></td>
        {#if status}<td class="status quiet">{t.status_text}</td>{/if}
        <td class="updated quiet"><wa-relative-time date={t.updated_at} sync></wa-relative-time></td>
      </tr>
    {/each}
  </tbody>
</table>

<style>
  .who {
    display: flex;
    min-width: 0;
    align-items: center;
    gap: var(--uf-space-sm);
  }
  table {
    table-layout: fixed;
  }
  tbody tr {
    cursor: pointer;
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
      display: grid;
      grid-template-columns: auto minmax(0, max-content) minmax(0, max-content) minmax(max-content, 1fr);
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
      grid-column: 1 / -1;
      /* Its words do not make the row wider. */
      contain: inline-size;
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
      grid-column: -2;
      width: auto;
      font-size: var(--wa-font-size-xs);
    }
    .status {
      order: 4;
      grid-column: 1 / -1;
      font-size: var(--wa-font-size-xs);
    }
  }
</style>
