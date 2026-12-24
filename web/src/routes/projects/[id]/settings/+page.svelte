<script lang="ts">
  // A project's settings: its name, Slack channel, env and repositories.
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { checked, value } from '#lib/dom.ts'
  import { envNames, envStatus } from '#lib/project.ts'
  import { q } from '#lib/queries.ts'
  import type { Project } from '#lib/types.ts'
  import Card from '#lib/ui/Card.svelte'
  import FormActions from '#lib/ui/FormActions.svelte'

  let { data } = $props()

  const projects = createQuery(() => q.projects())
  const workers = createQuery(() => q.workers())
  const project = $derived(projects.data?.find((p) => p.id === data.id))
  // The envs runs can go to: those the workers' machines have with
  // uniflow's kit.
  const envs = $derived(envNames(workers.data ?? []))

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
    <Card title="General">
      <div class="fields">
        <wa-input label="Name" required value={form.name} oninput={(e: Event) => form && (form.name = value(e))}></wa-input>
        <wa-input label="Slack channel ID" hint="Channel details → About, at the bottom. Invite the app to it."
          placeholder="C0123456789" value={form.slack_channel} oninput={(e: Event) => form && (form.slack_channel = value(e))}></wa-input>
        <wa-select label="Env" required value={form.env} onchange={(e: Event) => form && (form.env = value(e))}
          hint={form.env ? `${envStatus(workers.data ?? [], form.env).text}; a unibox env with uniflow’s kit` : 'No worker has an env with uniflow’s kit yet; see Workers.'}>
          {#each envs as env (env)}<wa-option value={env}>{env}</wa-option>{/each}
          {#if form.env && !envs.includes(form.env)}<wa-option value={form.env}>{form.env} (on no worker)</wa-option>{/if}
        </wa-select>
      </div>
    </Card>

    <Card title="Repositories">
      <wa-textarea aria-label="Repositories" hint="One per line: the URL and, optionally, its base branch. Each task clones them, each persona on a branch of its own."
        rows="4" class="code" placeholder="https://github.com/org/repo.git main" value={repos} oninput={(e: Event) => (repos = value(e))}></wa-textarea>
    </Card>

    <Card title="Control">
      <wa-switch checked={!!form.operator} onchange={(e: Event) => form && (form.operator = checked(e))}>
        uniflow's control project
        <span slot="hint">Its agents may plan uniflow's configuration: make projects and their Slack channels, change teams, start tasks. They
          only propose: you apply each plan, from its thread or <a href="/plans">Plans</a>. Give it a channel such as #all-hands.</span>
      </wa-switch>
    </Card>

    <FormActions busy={save.isPending} saved={save.isSuccess} error={save.error} cancel="Undo" oncancel={() => project && reset(project)}>
      <span class="quiet small">The lead and the team are under <a href="/projects/{data.id}/team">Team</a>.</span>
    </FormActions>
  </form>
{/if}

<style>
  form {
    max-width: var(--uf-form-max);
  }
</style>
