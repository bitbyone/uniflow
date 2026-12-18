<script lang="ts">
  import { onDestroy } from 'svelte'
  import { api } from '../lib/api'
  import { refetching } from '../lib/live.svelte'
  import { ago } from '../lib/format'
  import type { Project, Task } from '../lib/types'

  let tasks = $state<Task[]>([])
  let projects = $state<Project[]>([])
  let project = $state(0)
  let text = $state('')
  let error = $state('')
  let busy = $state(false)

  const projectName = (id: number) => projects.find((p) => p.id === id)?.name ?? `#${id}`

  const stop = refetching(async () => {
    ;[tasks, projects] = await Promise.all([api.tasks().then((t) => t ?? []), api.projects().then((p) => p ?? [])])
    if (!project && projects.length) project = projects[0].id
  }, (e) => e.kind === 'task.updated' || e.kind === 'config.updated')
  onDestroy(stop)

  async function open(ev: SubmitEvent) {
    ev.preventDefault()
    busy = true
    error = ''
    try {
      const t = await api.openTask(project, text)
      text = ''
      location.hash = `#/tasks/${t.id}`
    } catch (e) {
      error = (e as Error).message
    } finally {
      busy = false
    }
  }
</script>

<div class="stack">
  <form class="panel stack" onsubmit={open}>
    <h2>New task <span class="muted small">(normally a message in the project's Slack channel)</span></h2>
    {#if projects.length === 0}
      <p class="muted">No project yet. <a href="#/projects">Create one</a> first.</p>
    {:else}
      <div class="row">
        <select bind:value={project} style="max-width: 220px">
          {#each projects as p}<option value={p.id}>{p.name}</option>{/each}
        </select>
        <input class="grow" style="width:auto" placeholder="What should the agent do?" bind:value={text} />
        <button class="primary" disabled={busy || !text.trim()}>Start</button>
      </div>
      {#if error}<p class="error">{error}</p>{/if}
    {/if}
  </form>

  <div class="panel">
    <h2>Tasks</h2>
    {#if tasks.length === 0}
      <p class="muted">No tasks yet.</p>
    {:else}
      <div style="overflow-x:auto">
        <table>
          <thead><tr><th>#</th><th>Task</th><th>Project</th><th>State</th><th>Status</th><th>Updated</th></tr></thead>
          <tbody>
            {#each tasks as t (t.id)}
              <tr class="link" onclick={() => (location.hash = `#/tasks/${t.id}`)}>
                <td class="muted">{t.id}</td>
                <td><a href="#/tasks/{t.id}">{t.title}</a><div class="muted small">by {t.created_by}</div></td>
                <td>{projectName(t.project_id)}</td>
                <td><span class="badge s-{t.state}">{t.state.replace('_', ' ')}</span></td>
                <td class="muted">{t.status_text}</td>
                <td class="muted small">{ago(t.updated_at)}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}
  </div>
</div>
