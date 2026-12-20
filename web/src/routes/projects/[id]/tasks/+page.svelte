<script lang="ts">
  // A project's tasks, and a new one, led by whom the person picks.
  import { goto } from '$app/navigation'
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { value } from '#lib/dom.ts'
  import { stateLabel, stateVariant } from '#lib/format.ts'
  import { members } from '#lib/project.ts'
  import { q } from '#lib/queries.ts'
  import type { TaskState } from '#lib/types.ts'

  let { data } = $props()

  const projects = createQuery(() => q.projects())
  const personas = createQuery(() => q.personas())
  const tasks = createQuery(() => q.projectTasks(data.id))
  const project = $derived(projects.data?.find((p) => p.id === data.id))
  const team = $derived(project ? members(project, personas.data ?? []) : [])

  let text = $state('')
  let lead = $state('')
  // The flow it runs: '' for the project's default, 'free' for none.
  let flow = $state('')
  const flows = $derived(project?.flows ?? [])
  let filter = $state<'all' | 'active' | TaskState>('all')
  const shown = $derived(
    (tasks.data ?? []).filter((t) =>
      filter === 'all' ? true : filter === 'active' ? ['QUEUED', 'RUNNING', 'WAITING_HUMAN'].includes(t.state) : t.state === filter,
    ),
  )

  const open = createMutation(() => ({
    mutationFn: () => api.openTask(data.id, text, lead, flow),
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

<form class="panel new" onsubmit={submit}>
  <wa-textarea class="grow" rows="2" resize="auto" placeholder="What should the team do? A message that starts with a persona's name goes to it."
    value={text} oninput={(e: Event) => (text = value(e))}></wa-textarea>
  <div class="row">
    {#if flows.length}
      <wa-select size="s" class="lead" value={flow || '-'} onchange={(e: Event) => (flow = value(e) === '-' ? '' : value(e))}>
        <wa-option value="-">Flow: {project?.default_flow || 'free'} (default)</wa-option>
        {#if project?.default_flow}<wa-option value="free">Flow: free, the lead decides</wa-option>{/if}
        {#each flows.filter((f) => f.name !== project?.default_flow) as f (f.name)}<wa-option value={f.name}>Flow: {f.name}</wa-option>{/each}
      </wa-select>
    {/if}
    {#if team.length > 1 && (flow === 'free' || (!flow && !project?.default_flow))}
      <wa-select size="s" class="lead" value={lead || '-'} onchange={(e: Event) => (lead = value(e) === '-' ? '' : value(e))}>
        {#each team as m (m.name)}<wa-option value={m.lead ? '-' : m.name}>Led by {m.persona?.display_name ?? m.name}</wa-option>{/each}
      </wa-select>
    {/if}
    <span class="grow"></span>
    <wa-button size="s" variant="brand" type="submit" loading={open.isPending} disabled={!text.trim()}>
      <wa-icon slot="start" name="plus"></wa-icon> Start task
    </wa-button>
  </div>
  {#if open.error}<wa-callout variant="danger" size="s">{open.error.message}</wa-callout>{/if}
</form>

<div class="panel">
  <div class="row filters">
    {#each [['all', 'All'], ['active', 'Active'], ['WAITING_HUMAN', 'Waiting for you'], ['DONE', 'Done'], ['FAILED', 'Failed']] as [f, label] (f)}
      <wa-button size="s" appearance={filter === f ? 'filled' : 'plain'} onclick={() => (filter = f as typeof filter)}>{label}</wa-button>
    {/each}
  </div>
  {#if shown.length === 0}
    <p class="quiet">No tasks here.</p>
  {:else}
    <table class="dense">
      <thead><tr><th>#</th><th>Task</th><th>Lead</th><th>State</th><th>Status</th><th>Updated</th></tr></thead>
      <tbody>
        {#each shown as t (t.id)}
          <tr>
            <td class="id quiet">{t.id}</td>
            <td class="title"><a href="/tasks/{t.id}">{t.title}</a> <span class="quiet">· {t.created_by}</span></td>
            <td class="lead-cell">{t.lead}</td>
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
    flex-direction: column;
    gap: var(--wa-space-s);
    margin-bottom: var(--wa-space-m);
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
  .lead {
    min-width: 12rem;
  }
  .filters {
    margin-bottom: var(--wa-space-s);
  }
  table {
    width: 100%;
  }
  .title {
    overflow-wrap: anywhere;
  }
  @media (max-width: 700px) {
    thead {
      display: none;
    }
    tbody tr {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      gap: var(--wa-space-2xs) var(--wa-space-s);
      padding-block: var(--wa-space-xs);
      border-bottom: 1px solid var(--wa-color-surface-border);
    }
    td {
      padding: 0;
      border: none;
    }
    td.title {
      flex: 1 1 100%;
      order: -1;
    }
    td.id {
      display: none;
    }
    td.status {
      flex: 1 1 100%;
      font-size: var(--wa-font-size-s);
    }
  }
</style>
