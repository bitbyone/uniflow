<script lang="ts">
  // A flow, edited: its text is the flow; the graph beside it shows it,
  // and its forms change the text. The control plane checks it against
  // the project's team as it is written.
  import { goto } from '$app/navigation'
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { value } from '#lib/dom.ts'
  import { addStep, read, text } from '#lib/flow.ts'
  import { offered } from '#lib/offers.ts'
  import { members } from '#lib/project.ts'
  import { q } from '#lib/queries.ts'
  import { confirmed } from '#lib/ui/confirm.svelte.ts'
  import Card from '#lib/ui/Card.svelte'
  import ErrorNote from '#lib/ui/ErrorNote.svelte'
  import FlowGraph from '../FlowGraph.svelte'
  import StepForm from '../StepForm.svelte'

  let { data } = $props()

  const projects = createQuery(() => q.projects())
  const personas = createQuery(() => q.personas())
  const workers = createQuery(() => q.workers())
  const project = $derived(projects.data?.find((p) => p.id === data.id))
  const team = $derived(project ? members(project, personas.data ?? []).map((m) => m.name) : [])
  const offers = $derived(offered(workers.data ?? []))
  const isNew = $derived(data.name === 'new')

  // The text as saved, and as it is being edited.
  let saved = $state('')
  let source = $state('')
  let selected = $state<string | null>(null)
  let loaded = ''
  $effect(() => {
    if (!project || loaded === `${project.id}/${data.name}`) return
    loaded = `${project.id}/${data.name}`
    const f = project.flows?.find((x) => x.name === data.name)
    if (f) {
      saved = source = f.source
    } else {
      void api.flowExample().then((e) => {
        let name = 'build-review'
        for (let i = 2; project.flows?.some((x) => x.name === name); i++) name = `build-review-${i}`
        source = e.source.replace(/^name: .*$/m, `name: ${name}`)
        saved = ''
      })
    }
  })

  const parsed = $derived(read(source))
  // What the control plane finds wrong, a moment after the last change.
  let errors = $state<string[]>([])
  $effect(() => {
    const text = source
    if (!text) return
    const timer = setTimeout(() => {
      void api.checkFlow(data.id, text).then((r) => (errors = r.errors ?? [])).catch((e: Error) => (errors = [e.message]))
    }, 400)
    return () => clearTimeout(timer)
  })
  const changed = $derived(source !== saved)

  const save = createMutation(() => ({
    mutationFn: () => {
      const name = parsed.def?.name ?? ''
      const flows = (project!.flows ?? []).filter((f) => f.name !== data.name)
      const at = (project!.flows ?? []).findIndex((f) => f.name === data.name)
      flows.splice(at < 0 ? flows.length : at, 0, { name, source })
      const default_flow = project!.default_flow === data.name ? name : project!.default_flow
      return api.saveProject({ ...project!, flows, default_flow }).then(() => name)
    },
    onSuccess: (name) => {
      saved = source
      if (name !== data.name) {
        loaded = `${data.id}/${name}`
        void goto(`/projects/${data.id}/flows/${encodeURIComponent(name)}`, { replaceState: true })
      }
    },
  }))
  const remove = createMutation(() => ({
    mutationFn: () =>
      api.saveProject({
        ...project!,
        flows: (project!.flows ?? []).filter((f) => f.name !== data.name),
        default_flow: project!.default_flow === data.name ? '' : project!.default_flow,
      }),
    onSuccess: () => goto(`/projects/${data.id}/flows`),
  }))

  function add() {
    const { doc } = read(source)
    if (!doc || doc.errors.length) return
    selected = addStep(doc, team[0] ?? '')
    source = text(doc)
  }
  async function ask() {
    if (await confirmed({ title: `Remove flow ${data.name}?`, label: 'Remove', danger: true })) remove.mutate()
  }
</script>

{#if project}
  <div class="row tight">
    <wa-button appearance="plain" href="/projects/{data.id}/flows"><wa-icon slot="start" name="arrow-left"></wa-icon> Flows</wa-button>
    <h2>{parsed.def?.name || (isNew ? 'New flow' : data.name)}</h2>
    {#if project.default_flow === data.name}<span class="tag brand">Default</span>{/if}
    <div class="row tight buttons">
      {#if !isNew}
        <wa-button variant="danger" appearance="plain" loading={remove.isPending} onclick={ask}>
          <wa-icon slot="start" name="trash"></wa-icon> Remove
        </wa-button>
      {/if}
      <wa-button disabled={!changed} onclick={() => (source = saved)}>Undo changes</wa-button>
      <wa-button variant="brand" loading={save.isPending} disabled={(!changed && !isNew) || !!parsed.error || errors.length > 0} onclick={() => save.mutate()}>Save</wa-button>
    </div>
  </div>

  {#if parsed.error}
    <wa-callout variant="danger" size="s"><wa-icon slot="icon" name="triangle-exclamation"></wa-icon>{parsed.error}</wa-callout>
  {:else if errors.length}
    <wa-callout variant="warning" size="s">
      <wa-icon slot="icon" name="triangle-exclamation"></wa-icon>
      <ul class="plain">{#each errors as e (e)}<li>{e}</li>{/each}</ul>
    </wa-callout>
  {/if}
  <ErrorNote error={save.error ?? remove.error} />

  <div class="editor">
    <Card title="Text">
      <wa-textarea class="code" aria-label="The flow's text" rows="28" resize="vertical" spellcheck="false" value={source}
        oninput={(e: Event) => (source = value(e))}></wa-textarea>
    </Card>
    <div class="stack">
      <Card title="Graph" hint="Pick a step to change it; the text changes with it.">
        {#snippet actions()}<wa-button size="s" disabled={!!parsed.error} onclick={add}><wa-icon slot="start" name="plus"></wa-icon> Step</wa-button>{/snippet}
        {#if parsed.def}<FlowGraph def={parsed.def} {team} bind:selected />{/if}
      </Card>
      {#if selected && parsed.def?.steps && selected in parsed.def.steps}
        <Card title="Step {selected}">
          <StepForm {source} def={parsed.def} name={selected} {team} personas={personas.data ?? []} {offers}
            onchange={(s) => (source = s)} onrename={(n) => (selected = n)} />
        </Card>
      {/if}
    </div>
  </div>
{/if}

<style>
  .buttons {
    flex: 1;
    justify-content: flex-end;
  }
  @media (max-width: 700px) {
    .buttons {
      flex-basis: 100%;
    }
  }
  .editor {
    display: grid;
    grid-template-columns: minmax(0, 5fr) minmax(0, 6fr);
    gap: var(--uf-gap);
    align-items: start;
  }
  @media (max-width: 1000px) {
    .editor {
      grid-template-columns: minmax(0, 1fr);
    }
  }
</style>
