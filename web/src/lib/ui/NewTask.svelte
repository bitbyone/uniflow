<script lang="ts">
  // The button that starts a task, and its dialog: what to do, in which
  // project, by which flow or led by whom.
  import { goto } from '$app/navigation'
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { value } from '#lib/dom.ts'
  import { members, onlyProjects } from '#lib/project.ts'
  import { q } from '#lib/queries.ts'
  import Avatar from './Avatar.svelte'
  import Dialog from './Dialog.svelte'
  import Full from './Full.svelte'

  // A project's own page starts it there; elsewhere the person picks.
  let { project: here = 0 }: { project?: number } = $props()

  const projects = createQuery(() => q.projects())
  const personas = createQuery(() => q.personas())

  const list = $derived(onlyProjects(projects.data))

  // In the page until it has closed.
  let mounted = $state(false)
  let shown = $state(false)
  let picked = $state(0)
  let text = $state('')
  let lead = $state('')
  // The flow it runs: '' for the project's default, 'free' for none.
  let flow = $state('')

  const project = $derived(projects.data?.find((p) => p.id === (here || picked)) ?? (here ? undefined : list[0]))
  const flows = $derived(project?.flows ?? [])
  const asks = $derived(project?.room ? 'What do you want to know or have done?' : 'What should the team do?')
  const team = $derived(project ? members(project, personas.data ?? []) : [])

  const open = createMutation(() => ({
    mutationFn: () => api.openTask(project!.id, text, lead, flow),
    onSuccess: (t) => {
      shown = false
      text = ''
      lead = ''
      flow = ''
      void goto(`/tasks/${t.id}`)
    },
  }))
</script>

<wa-button variant="brand" onclick={() => (mounted = shown = true)}><wa-icon slot="start" name="plus"></wa-icon> New task</wa-button>

{#if mounted}
<Dialog title="New task" bind:open={shown} fresh onclose={() => (mounted = false)} label="Start task" busy={open.isPending} disabled={!text.trim() || !project} error={open.error}
  onsubmit={!here && !list.length ? undefined : () => open.mutate()}>
  {#if !here && !list.length}
    <p class="quiet">No project yet. <a href="/projects">Create one</a> to start tasks.</p>
  {:else}
      <Full label={asks}>
        <wa-textarea rows="4" resize="auto" label={asks} hint="A message that starts with a persona's name goes to it."
          value={text} oninput={(e: Event) => (text = value(e))}></wa-textarea>
      </Full>
      <div class="fields">
        {#if !here}
          <wa-select label="Project" value={String(project?.id ?? '')} onchange={(e: Event) => {
            picked = Number(value(e))
            lead = flow = ''
          }}>
            {#each list as p (p.id)}<wa-option value={String(p.id)}>{p.name}</wa-option>{/each}
          </wa-select>
        {/if}
        {#if flows.length}
          <wa-select label="Flow" value={flow || '-'} onchange={(e: Event) => (flow = value(e) === '-' ? '' : value(e))}>
            <wa-option value="-">{project?.default_flow || 'Free, the lead decides'} (default)</wa-option>
            {#if project?.default_flow}<wa-option value="free">Free, the lead decides</wa-option>{/if}
            {#each flows.filter((f) => f.name !== project?.default_flow) as f (f.name)}<wa-option value={f.name}>{f.name}</wa-option>{/each}
          </wa-select>
        {/if}
        {#if team.length > 1 && (flow === 'free' || (!flow && !project?.default_flow))}
          <wa-select label="Led by" value={lead || '-'} onchange={(e: Event) => (lead = value(e) === '-' ? '' : value(e))}>
            {#each team as m (m.name)}<wa-option value={m.lead ? '-' : m.name}><Avatar tiny slot="start" icon={m.persona?.icon} face={m.persona?.face} />{m.persona?.display_name ?? m.name}</wa-option>{/each}
          </wa-select>
        {/if}
      </div>
  {/if}
</Dialog>
{/if}
