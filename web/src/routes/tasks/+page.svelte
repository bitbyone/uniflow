<script lang="ts">
  import { goto } from '$app/navigation'
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { value } from '#lib/dom.ts'
  import { stateLabel, stateVariant } from '#lib/format.ts'
  import { q } from '#lib/queries.ts'

  const tasks = createQuery(() => q.tasks())
  const projects = createQuery(() => q.projects())

  let project = $state('')
  let text = $state('')
  const chosen = $derived(project || String(projects.data?.[0]?.id ?? ''))
  const projectName = (id: number) => projects.data?.find((p) => p.id === id)?.name ?? `#${id}`

  const open = createMutation(() => ({
    mutationFn: () => api.openTask(Number(chosen), text),
    onSuccess: (t) => {
      text = ''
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
    <wa-select size="s" value={chosen} onchange={(e: Event) => (project = value(e))} style="min-width: 12rem">
      {#each projects.data ?? [] as p}<wa-option value={String(p.id)}>{p.name}</wa-option>{/each}
    </wa-select>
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
            <td class="quiet">{t.id}</td>
            <td><a href="/tasks/{t.id}">{t.title}</a> <span class="quiet">· {t.created_by}</span></td>
            <td>{projectName(t.project_id)}</td>
            <td><wa-badge variant={stateVariant[t.state]} appearance="outlined" pill>{stateLabel(t.state)}</wa-badge></td>
            <td class="quiet">{t.status_text}</td>
            <td class="quiet"><wa-relative-time date={t.updated_at} sync></wa-relative-time></td>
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
  .grow {
    flex: 1;
    min-width: 16rem;
  }
  table {
    width: 100%;
  }
</style>
