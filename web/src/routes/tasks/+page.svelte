<script lang="ts">
  import { goto } from '$app/navigation'
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { value } from '#lib/dom.ts'
  import { stateLabel, stateVariant } from '#lib/format.ts'
  import { q } from '#lib/queries.ts'

  const tasks = createQuery(() => q.tasks())
  const projects = createQuery(() => q.projects())
  const personas = createQuery(() => q.personas())

  let project = $state('')
  let text = $state('')
  let lead = $state('')
  const chosen = $derived(project || String(projects.data?.[0]?.id ?? ''))
  const chosenProject = $derived(projects.data?.find((p) => String(p.id) === chosen))
  // Who may lead it: the project's lead, its default, or one of its team.
  const team = $derived(chosenProject?.team ?? [])
  const displayName = (name: string) => personas.data?.find((p) => p.name === name)?.display_name ?? name
  const projectName = (id: number) => projects.data?.find((p) => p.id === id)?.name ?? `#${id}`

  const open = createMutation(() => ({
    mutationFn: () => api.openTask(Number(chosen), text, team.includes(lead) ? lead : ''),
    onSuccess: (t) => {
      text = ''
      lead = ''
      void goto(`/tasks/${t.id}`)
    },
  }))

  function submit(e: SubmitEvent) {
    e.preventDefault()
    if (text.trim()) open.mutate()
  }
</script>

<div class="page-title"><h1>Tasks</h1></div>

<form class="panel new" onsubmit={submit}>
  {#if projects.data?.length === 0}
    <span class="quiet">No project yet — <a href="/projects">create one</a> to start tasks.</span>
  {:else}
    <wa-select size="s" class="project" value={chosen} onchange={(e: Event) => (project = value(e))}>
      {#each projects.data ?? [] as p}<wa-option value={String(p.id)}>{p.name}</wa-option>{/each}
    </wa-select>
    {#if team.length}
      <wa-select size="s" class="project" value={team.includes(lead) ? lead : '-'} onchange={(e: Event) => (lead = value(e) === '-' ? '' : value(e))}>
        <wa-option value="-">Led by {displayName(chosenProject?.persona ?? '')}</wa-option>
        {#each team as m (m)}<wa-option value={m}>Led by {displayName(m)}</wa-option>{/each}
      </wa-select>
    {/if}
    <wa-input size="s" class="grow" placeholder="What should the agent do? (normally a message in the project's Slack channel)"
      value={text} oninput={(e: Event) => (text = value(e))}></wa-input>
    <wa-button size="s" variant="brand" type="submit" loading={open.isPending} disabled={!text.trim()}>
      <wa-icon slot="start" name="plus"></wa-icon> Start
    </wa-button>
  {/if}
  {#if open.error}<wa-callout variant="danger" size="s">{open.error.message}</wa-callout>{/if}
</form>

<div class="panel">
  {#if tasks.data?.length === 0}
    <p class="quiet">No tasks yet.</p>
  {:else}
    <table class="dense">
      <thead><tr><th>#</th><th>Task</th><th>Project</th><th>State</th><th>Status</th><th>Updated</th></tr></thead>
      <tbody>
        {#each tasks.data ?? [] as t (t.id)}
          <tr>
            <td class="id quiet">{t.id}</td>
            <td class="title"><a href="/tasks/{t.id}">{t.title}</a> <span class="quiet">· {t.created_by}</span></td>
            <td class="project"><a href="/projects/{t.project_id}">{projectName(t.project_id)}</a></td>
            <td class="state"><wa-badge variant={stateVariant[t.state]} appearance="outlined" pill>{stateLabel(t.state)}</wa-badge></td>
            <td class="status quiet">{t.status_text}</td>
            <td class="updated quiet"><wa-relative-time date={t.updated_at} sync></wa-relative-time></td>
          </tr>
        {/each}
      </tbody>
    </table>
  {/if}
</div>

<style>
  .new {
    display: flex;
    flex-wrap: wrap;
    gap: var(--wa-space-s);
    align-items: center;
    margin-bottom: var(--wa-space-m);
  }
  .project {
    min-width: 12rem;
  }
  .grow {
    flex: 1;
    min-width: 16rem;
  }
  table {
    width: 100%;
  }
  /* A phone: each task a card of two or three lines, not a row of six
     columns. */
  @media (max-width: 700px) {
    .new > * {
      flex: 1 1 100%;
      min-width: 0;
    }
    thead {
      display: none;
    }
    tbody tr {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      gap: var(--wa-space-2xs) var(--wa-space-s);
      padding-block: var(--wa-space-s);
      border-top: none;
      border-bottom: 1px solid var(--wa-color-surface-border);
    }
    tbody tr:first-child {
      padding-top: 0;
    }
    tbody tr:last-child {
      border-bottom: none;
    }
    td {
      padding: 0;
      border: none;
    }
    td.id {
      display: none;
    }
    td.title {
      flex: 1 1 100%;
      display: -webkit-box;
      -webkit-line-clamp: 2;
      line-clamp: 2;
      -webkit-box-orient: vertical;
      overflow: hidden;
      overflow-wrap: anywhere;
    }
    tbody tr {
      position: relative;
    }
    td.title a {
      font-weight: var(--wa-font-weight-semibold);
      text-decoration: none;
    }
    /* The whole card opens the task. */
    td.title a::after {
      content: '';
      position: absolute;
      inset: 0;
    }
    td.state {
      order: 1;
    }
    td.project {
      order: 2;
      flex: 0 1 auto;
      min-width: 0;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
      color: var(--wa-color-text-quiet);
    }
    td.updated {
      order: 3;
      margin-left: auto;
      white-space: nowrap;
      font-size: var(--wa-font-size-s);
    }
    td.status {
      order: 4;
      flex: 1 1 100%;
      font-size: var(--wa-font-size-s);
    }
    td.status:empty {
      display: none;
    }
  }
</style>
