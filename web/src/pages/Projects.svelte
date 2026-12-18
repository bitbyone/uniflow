<script lang="ts">
  import { onDestroy } from 'svelte'
  import { api } from '../lib/api'
  import { refetching } from '../lib/live.svelte'
  import type { Persona, Project } from '../lib/types'

  let projects = $state<Project[]>([])
  let personas = $state<Persona[]>([])
  let editing = $state<Project | null>(null)
  let repos = $state('')
  let error = $state('')

  const stop = refetching(async () => {
    ;[projects, personas] = await Promise.all([api.projects().then((p) => p ?? []), api.personas().then((p) => p ?? [])])
  }, (e) => e.kind === 'config.updated')
  onDestroy(stop)

  function edit(p?: Project) {
    error = ''
    editing = p ? structuredClone($state.snapshot(p)) : { id: 0, name: '', slack_channel: '', repos: [], env: '', persona: personas[0]?.name ?? '' }
    repos = (editing.repos ?? []).map((r) => (r.base_branch ? `${r.url} ${r.base_branch}` : r.url)).join('\n')
  }

  async function save(ev: SubmitEvent) {
    ev.preventDefault()
    if (!editing) return
    editing.repos = repos.split('\n').map((l) => l.trim()).filter(Boolean).map((l) => {
      const [url, base_branch = ''] = l.split(/\s+/)
      return { url, base_branch }
    })
    try {
      await api.saveProject(editing)
      editing = null
    } catch (e) {
      error = (e as Error).message
    }
  }
</script>

<div class="row" style="margin-bottom:16px">
  <h1 class="grow" style="margin:0">Projects</h1>
  <button class="primary" onclick={() => edit()}>New project</button>
</div>

{#if editing}
  <form class="panel stack" onsubmit={save} style="margin-bottom:16px">
    <h2>{editing.id ? `Edit ${editing.name}` : 'New project'}</h2>
    <div class="cols">
      <label>Name<input bind:value={editing.name} required /></label>
      <label>Slack channel ID<input bind:value={editing.slack_channel} placeholder="C0123456789" /></label>
      <label>unibox env<input bind:value={editing.env} required placeholder="uniflow" /></label>
      <label>Persona
        <select bind:value={editing.persona}>{#each personas as p}<option value={p.name}>{p.display_name}</option>{/each}</select>
      </label>
    </div>
    <label>Repositories: one per line, URL and optionally its base branch
      <textarea class="mono" rows="3" bind:value={repos} placeholder="https://github.com/org/repo.git main"></textarea>
    </label>
    {#if error}<p class="error">{error}</p>{/if}
    <div class="row"><button class="primary">Save</button><button type="button" onclick={() => (editing = null)}>Cancel</button></div>
  </form>
{/if}

<div class="panel" style="overflow-x:auto">
  {#if projects.length === 0}
    <p class="muted">No projects. A project is a Slack channel and the repositories its tasks work on.</p>
  {:else}
    <table>
      <thead><tr><th>Name</th><th>Slack channel</th><th>Repositories</th><th>Env</th><th>Persona</th><th></th></tr></thead>
      <tbody>
        {#each projects as p (p.id)}
          <tr>
            <td><a href="#/tasks" onclick={() => null}>{p.name}</a></td>
            <td><code>{p.slack_channel || '—'}</code></td>
            <td>{#each p.repos ?? [] as r}<div><code>{r.url}</code> <span class="muted small">{r.base_branch}</span></div>{/each}</td>
            <td>{p.env}</td>
            <td>{p.persona}</td>
            <td><button onclick={() => edit(p)}>Edit</button></td>
          </tr>
        {/each}
      </tbody>
    </table>
  {/if}
</div>

<style>
  .cols { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(200px, 100%), 1fr)); gap: 12px; }
</style>
