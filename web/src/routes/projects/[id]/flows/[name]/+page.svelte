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
</script>

{#if project}
  <div class="bar">
    <wa-button size="s" appearance="plain" href="/projects/{data.id}/flows"><wa-icon slot="start" name="arrow-left"></wa-icon> Flows</wa-button>
    <h2>{parsed.def?.name || (isNew ? 'New flow' : data.name)}</h2>
    {#if project.default_flow === data.name}<wa-tag size="s" variant="brand">default</wa-tag>{/if}
    <span class="grow"></span>
    {#if !isNew}
      <wa-button size="s" variant="danger" appearance="plain" loading={remove.isPending} onclick={() => confirm(`Remove flow ${data.name}?`) && remove.mutate()}>
        <wa-icon slot="start" name="trash"></wa-icon> Remove
      </wa-button>
    {/if}
    <wa-button size="s" disabled={!changed} onclick={() => (source = saved)}>Undo changes</wa-button>
    <wa-button size="s" variant="brand" loading={save.isPending} disabled={(!changed && !isNew) || !!parsed.error || errors.length > 0} onclick={() => save.mutate()}>Save</wa-button>
  </div>

  {#if parsed.error}
    <wa-callout variant="danger" size="s"><wa-icon slot="icon" name="triangle-exclamation"></wa-icon>{parsed.error}</wa-callout>
  {:else if errors.length}
    <wa-callout variant="warning" size="s">
      <wa-icon slot="icon" name="triangle-exclamation"></wa-icon>
      <ul class="errors">{#each errors as e (e)}<li>{e}</li>{/each}</ul>
    </wa-callout>
  {/if}
  {#if save.error}<wa-callout variant="danger" size="s">{save.error.message}</wa-callout>{/if}

  <div class="editor">
    <section class="panel text">
      <h3>Text</h3>
      <wa-textarea class="code" rows="28" resize="vertical" spellcheck="false" value={source}
        oninput={(e: Event) => (source = value(e))}></wa-textarea>
    </section>
    <div class="right">
      <section class="panel">
        <div class="row">
          <h3>Graph</h3>
          <span class="grow"></span>
          <wa-button size="s" disabled={!!parsed.error} onclick={add}><wa-icon slot="start" name="plus"></wa-icon> Step</wa-button>
        </div>
        {#if parsed.def}
          <FlowGraph def={parsed.def} {team} bind:selected />
          <p class="quiet hint">Pick a step to change it; the text changes with it.</p>
        {/if}
      </section>
      {#if selected && parsed.def?.steps && selected in parsed.def.steps}
        <section class="panel">
          <h3>Step {selected}</h3>
          <StepForm {source} def={parsed.def} name={selected} {team} personas={personas.data ?? []} {offers}
            onchange={(s) => (source = s)} onrename={(n) => (selected = n)} />
        </section>
      {/if}
    </div>
  </div>
{/if}

<style>
  .bar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-xs);
    margin-bottom: var(--wa-space-s);
  }
  h2 {
    margin: 0;
    font-size: var(--wa-font-size-l);
  }
  h3 {
    margin: 0 0 var(--wa-space-s);
    font-size: var(--wa-font-size-m);
  }
  .grow {
    flex: 1;
  }
  .row {
    display: flex;
    align-items: baseline;
    gap: var(--wa-space-xs);
  }
  .errors {
    margin: 0;
    padding-left: var(--wa-space-m);
  }
  .editor {
    display: grid;
    grid-template-columns: minmax(0, 5fr) minmax(0, 6fr);
    gap: var(--wa-space-m);
    margin-top: var(--wa-space-s);
  }
  @media (max-width: 1000px) {
    .editor {
      grid-template-columns: minmax(0, 1fr);
    }
  }
  .right {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-m);
    min-width: 0;
  }
  .code::part(textarea) {
    font-family: var(--wa-font-family-code);
    font-size: var(--wa-font-size-s);
    line-height: 1.5;
  }
  .hint {
    font-size: var(--wa-font-size-xs);
    margin: var(--wa-space-xs) 0 0;
  }
</style>
