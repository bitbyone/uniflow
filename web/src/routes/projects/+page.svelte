<script lang="ts">
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { checked, onClosed, value } from '#lib/dom.ts'
  import { q } from '#lib/queries.ts'
  import type { Project } from '#lib/types.ts'

  const projects = createQuery(() => q.projects())
  const personas = createQuery(() => q.personas())
  const workers = createQuery(() => q.workers())
  // The envs runs can go to: those the workers' machines have with
  // uniflow's kit.
  const envs = $derived(
    [...new Set((workers.data ?? []).filter((w) => w.approved).flatMap((w) => (w.status.machine?.envs ?? []).filter((e) => e.kit).map((e) => e.name)))].sort(),
  )

  let editing = $state<Project | null>(null)
  let repos = $state('')

  const save = createMutation(() => ({
    mutationFn: (p: Project) => api.saveProject(p),
    onSuccess: () => (editing = null),
  }))

  function edit(p?: Project) {
    save.reset()
    editing = p
      ? ($state.snapshot(p) as Project)
      : { id: 0, name: '', slack_channel: '', repos: [], env: envs[0] ?? '', persona: personas.data?.[0]?.name ?? '', team: [] }
    repos = (editing.repos ?? []).map((r) => (r.base_branch ? `${r.url} ${r.base_branch}` : r.url)).join('\n')
  }

  function submit(e: SubmitEvent) {
    e.preventDefault()
    if (!editing) return
    const parsed = repos.split('\n').map((l) => l.trim()).filter(Boolean).map((l) => {
      const [url, base_branch = ''] = l.split(/\s+/)
      return { url, base_branch }
    })
    save.mutate({ ...editing, repos: parsed, team: (editing.team ?? []).filter((t) => t !== editing!.persona) })
  }

  const displayName = (name: string) => personas.data?.find((p) => p.name === name)?.display_name ?? name

  function onTeam(name: string, on: boolean) {
    if (!editing) return
    const team = (editing.team ?? []).filter((t) => t !== name)
    editing.team = on ? [...team, name] : team
  }
</script>

<div class="page-title">
  <h1>Projects</h1>
  <wa-button size="s" variant="brand" onclick={() => edit()}><wa-icon slot="start" name="plus"></wa-icon> New project</wa-button>
</div>

<div class="panel">
  {#if projects.data?.length === 0}
    <p class="quiet">No projects. A project is a Slack channel and the repositories its tasks work on.</p>
  {:else}
    <table class="dense">
      <thead><tr><th>Name</th><th>Slack channel</th><th>Repositories</th><th>Env</th><th>Team</th><th></th></tr></thead>
      <tbody>
        {#each projects.data ?? [] as p (p.id)}
          <tr>
            <td class="name"><b>{p.name}</b></td>
            <td data-label="Slack"><code>{p.slack_channel || '—'}</code></td>
            <td class="repos">{#each p.repos ?? [] as r}<div><code>{r.url}</code> <span class="quiet">{r.base_branch}</span></div>{/each}</td>
            <td data-label="Env">{p.env}{#if !envs.includes(p.env)} <span class="quiet">(on no worker)</span>{/if}</td>
            <td data-label="Team"><b>{displayName(p.persona)}</b>{#each p.team ?? [] as m (m)}, {displayName(m)}{/each}</td>
            <td class="edit"><wa-button size="s" appearance="plain" onclick={() => edit(p)}><wa-icon name="pen" label="Edit"></wa-icon></wa-button></td>
          </tr>
        {/each}
      </tbody>
    </table>
  {/if}
</div>

<wa-dialog label={editing?.id ? `Project ${editing.name}` : 'New project'} open={!!editing} onwa-after-hide={onClosed(() => (editing = null))} style="--width: 44rem">
  {#if editing}
    <form class="stack" onsubmit={submit}>
      <div class="cols">
        <wa-input label="Name" required value={editing.name} oninput={(e: Event) => editing && (editing.name = value(e))}></wa-input>
        <wa-input label="Slack channel ID" placeholder="C0123456789" value={editing.slack_channel} oninput={(e: Event) => editing && (editing.slack_channel = value(e))}></wa-input>
        <wa-select label="Env" required hint={envs.length ? 'a unibox env with uniflow’s kit, on a worker' : 'no worker has an env with uniflow’s kit yet; see Workers'}
          value={editing.env} onchange={(e: Event) => editing && (editing.env = value(e))}>
          {#each envs as env (env)}<wa-option value={env}>{env}</wa-option>{/each}
          {#if editing.env && !envs.includes(editing.env)}
            <wa-option value={editing.env}>{editing.env} (on no worker)</wa-option>
          {/if}
        </wa-select>
        <wa-select label="Lead" hint="leads its tasks, and hands work to the team" value={editing.persona}
          onchange={(e: Event) => editing && (editing.persona = value(e))}>
          {#each personas.data ?? [] as p}<wa-option value={p.name}>{p.display_name}</wa-option>{/each}
        </wa-select>
      </div>
      <fieldset class="team">
        <legend>Team</legend>
        <p class="quiet">The personas the lead may bring in. A message that starts with one's name (<code>reviewer: …</code>) goes to it, or makes it lead a new task.</p>
        {#each (personas.data ?? []).filter((p) => p.name !== editing?.persona) as p (p.name)}
          <wa-checkbox checked={(editing.team ?? []).includes(p.name)} onchange={(e: Event) => onTeam(p.name, checked(e))}>
            {p.display_name} <span class="quiet">{p.name} · {p.agent}{p.model ? ` · ${p.model}` : ''}</span>
          </wa-checkbox>
        {:else}
          <span class="quiet">No other persona yet.</span>
        {/each}
      </fieldset>
      <wa-textarea label="Repositories" hint="One per line: the URL and, optionally, its base branch" rows="3" class="code"
        placeholder="https://github.com/org/repo.git main" value={repos} oninput={(e: Event) => (repos = value(e))}></wa-textarea>
      {#if save.error}<wa-callout variant="danger" size="s">{save.error.message}</wa-callout>{/if}
      <div class="row">
        <span class="grow"></span>
        <wa-button onclick={() => (editing = null)}>Cancel</wa-button>
        <wa-button variant="brand" type="submit" loading={save.isPending}>Save</wa-button>
      </div>
    </form>
  {/if}
</wa-dialog>

<style>
  table {
    width: 100%;
  }
  .team {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-xs);
    border: none;
    padding: 0;
    margin: 0;
  }
  .team legend {
    font-weight: var(--wa-font-weight-semibold);
    padding: 0;
  }
  .team p {
    margin: 0;
  }
  .repos code {
    overflow-wrap: anywhere;
  }
  /* A phone: each project a card, its name and edit button on top. */
  @media (max-width: 700px) {
    thead {
      display: none;
    }
    tbody tr {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      gap: var(--wa-space-2xs) var(--wa-space-m);
      padding-block: var(--wa-space-xs);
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
    td.name {
      order: -2;
      flex: 1;
    }
    td.edit {
      order: -1;
    }
    td.repos {
      flex: 1 1 100%;
      font-size: var(--wa-font-size-s);
    }
    td[data-label] {
      order: 1;
    }
    td[data-label]::before {
      content: attr(data-label) ' ';
      color: var(--wa-color-text-quiet);
      font-size: var(--wa-font-size-s);
    }
  }
  .stack {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-s);
  }
  .cols {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(16rem, 100%), 1fr));
    gap: var(--wa-space-s);
  }
  .row {
    display: flex;
    gap: var(--wa-space-xs);
  }
  .grow {
    flex: 1;
  }
  .code::part(textarea) {
    font-family: var(--wa-font-family-code);
  }
</style>
