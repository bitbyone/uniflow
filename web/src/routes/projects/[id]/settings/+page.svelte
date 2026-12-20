<script lang="ts">
  // A project's settings: its name, Slack channel, env and repositories.
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { value } from '#lib/dom.ts'
  import { envStatus } from '#lib/project.ts'
  import { q } from '#lib/queries.ts'
  import type { Project } from '#lib/types.ts'

  let { data } = $props()

  const projects = createQuery(() => q.projects())
  const workers = createQuery(() => q.workers())
  const project = $derived(projects.data?.find((p) => p.id === data.id))
  // The envs runs can go to: those the workers' machines have with
  // uniflow's kit.
  const envs = $derived(
    [...new Set((workers.data ?? []).filter((w) => w.approved).flatMap((w) => (w.status.machine?.envs ?? []).filter((e) => e.kit).map((e) => e.name)))].sort(),
  )

  let form = $state<Project | null>(null)
  let repos = $state('')
  let loaded = 0
  function reset(p: Project) {
    form = $state.snapshot(p) as Project
    repos = (p.repos ?? []).map((r) => (r.base_branch ? `${r.url} ${r.base_branch}` : r.url)).join('\n')
  }
  $effect(() => {
    if (project && loaded !== project.id) {
      loaded = project.id
      reset(project)
    }
  })

  const save = createMutation(() => ({
    mutationFn: (p: Project) => api.saveProject(p),
    onSuccess: (p) => reset(p),
  }))

  function submit(e: SubmitEvent) {
    e.preventDefault()
    if (!form) return
    const parsed = repos.split('\n').map((l) => l.trim()).filter(Boolean).map((l) => {
      const [url, base_branch = ''] = l.split(/\s+/)
      return { url, base_branch }
    })
    save.mutate({ ...form, repos: parsed })
  }
</script>

{#if form}
  <form class="stack" onsubmit={submit}>
    <section class="panel stack">
      <h2>General</h2>
      <div class="cols">
        <wa-input label="Name" required value={form.name} oninput={(e: Event) => form && (form.name = value(e))}></wa-input>
        <wa-input label="Slack channel ID" hint="channel details → About, at the bottom; invite the app to it"
          placeholder="C0123456789" value={form.slack_channel} oninput={(e: Event) => form && (form.slack_channel = value(e))}></wa-input>
      </div>
    </section>

    <section class="panel stack">
      <h2>Where it runs</h2>
      <wa-select label="Env" required value={form.env} onchange={(e: Event) => form && (form.env = value(e))}
        hint={form.env ? `${envStatus(workers.data ?? [], form.env).text}; a unibox env with uniflow’s kit` : 'no worker has an env with uniflow’s kit yet; see Workers'}>
        {#each envs as env (env)}<wa-option value={env}>{env}</wa-option>{/each}
        {#if form.env && !envs.includes(form.env)}<wa-option value={form.env}>{form.env} (on no worker)</wa-option>{/if}
      </wa-select>
    </section>

    <section class="panel stack">
      <h2>Repositories</h2>
      <wa-textarea label="Repositories" hint="One per line: the URL and, optionally, its base branch. Each task clones them, each persona on a branch of its own."
        rows="4" class="code" placeholder="https://github.com/org/repo.git main" value={repos} oninput={(e: Event) => (repos = value(e))}></wa-textarea>
    </section>

    <section class="panel stack">
      <h2>Control</h2>
      <wa-switch checked={!!form.operator} onchange={(e: Event) => form && (form.operator = (e.currentTarget as HTMLInputElement).checked)}>
        uniflow's control project
      </wa-switch>
      <p class="quiet">
        Its agents may plan uniflow's configuration: make projects and their Slack channels, change teams, start tasks. They
        only propose: you apply each plan, from its thread or <a href="/plans">Plans</a>. Give it a channel such as #all-hands.
      </p>
    </section>

    {#if save.error}<wa-callout variant="danger" size="s">{save.error.message}</wa-callout>{/if}
    {#if save.isSuccess}<wa-callout variant="success" size="s"><wa-icon slot="icon" name="circle-check"></wa-icon> Saved.</wa-callout>{/if}
    <div class="row">
      <span class="quiet">The lead and the team are under <a href="/projects/{data.id}/team">Team</a>.</span>
      <span class="grow"></span>
      <wa-button onclick={() => project && reset(project)}>Undo</wa-button>
      <wa-button variant="brand" type="submit" loading={save.isPending}>Save</wa-button>
    </div>
  </form>
{/if}

<style>
  .stack {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-s);
  }
  form.stack {
    gap: var(--wa-space-m);
    max-width: 52rem;
  }
  h2 {
    margin: 0;
    font-size: var(--wa-font-size-m);
  }
  .cols {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(16rem, 100%), 1fr));
    gap: var(--wa-space-s);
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
  .code::part(textarea) {
    font-family: var(--wa-font-family-code);
    font-size: var(--wa-font-size-s);
  }
</style>
