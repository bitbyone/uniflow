<script lang="ts">
  // One persona in the project: a map of all it is given, each thing open
  // to be read, changed, added and taken away.
  import { createQuery } from '@tanstack/svelte-query'
  import { emoji } from '#lib/format.ts'
  import ItemDialog from '#lib/knowledge/ItemDialog.svelte'
  import BriefDialog from '#lib/persona/BriefDialog.svelte'
  import Detail from '#lib/persona/Detail.svelte'
  import type { Giving } from '#lib/persona/give.ts'
  import GiveDialog from '#lib/persona/GiveDialog.svelte'
  import Library from '#lib/persona/Library.svelte'
  import { personaMap, type MapNode } from '#lib/persona/map.ts'
  import PersonaMap from '#lib/persona/PersonaMap.svelte'
  import TokenBar from '#lib/persona/TokenBar.svelte'
  import { members } from '#lib/project.ts'
  import { q } from '#lib/queries.ts'
  import Card from '#lib/ui/Card.svelte'
  import ErrorNote from '#lib/ui/ErrorNote.svelte'
  import Tabs from '#lib/ui/Tabs.svelte'
  import type { Assignment, KnowledgeKind, MCPAssignment } from '#lib/types.ts'

  let { data } = $props()

  const projects = createQuery(() => q.projects())
  const personas = createQuery(() => q.personas())
  const registry = createQuery(() => q.knowledge())
  const servers = createQuery(() => q.mcp())
  const preview = createQuery(() => q.personaPreview(data.id, data.name))
  const project = $derived(projects.data?.find((p) => p.id === data.id))
  const team = $derived(project ? members(project, personas.data ?? []) : [])

  const map = $derived(preview.data ? personaMap(preview.data, registry.data, servers.data) : undefined)
  const who = $derived.by((): MapNode[] => {
    const p = preview.data
    if (!p) return []
    return [
      { id: 'persona', icon: 'user', title: `${emoji(p.persona.icon)} ${p.persona.display_name}`, sub: 'show all it gets', scope: 'builtin' },
      { id: 'agent', icon: 'robot', title: p.persona.agent, sub: [p.persona.model || 'default model', p.persona.effort].filter(Boolean).join(' · '), scope: 'everywhere', tokens: p.measured?.own },
    ]
  })

  // One side at a time: the library, or a node's detail.
  let selected = $state('')
  let library = $state(false)
  let tab = $state<KnowledgeKind | 'mcp'>('skill')
  let brief = $state(false)
  let dragged = $state<Giving | null>(null)
  let giving = $state<{ thing: Giving; from?: Assignment | MCPAssignment } | null>(null)
  let writing = $state<KnowledgeKind | null>(null)

  function select(id: string) {
    if (id === 'persona') {
      brief = true
      return
    }
    library = false
    selected = selected === id ? '' : id
  }
  function add(kind: KnowledgeKind | 'mcp') {
    selected = ''
    tab = kind
    library = true
  }
  // A place in the map is of one persona.
  $effect(() => {
    void data.name
    selected = ''
  })
</script>

<div class="row tight">
  <Tabs tabs={team.map((m) => ({ label: `${emoji(m.persona?.icon ?? '')} ${m.persona?.display_name ?? m.name}`, href: `/projects/${data.id}/team/${encodeURIComponent(m.name)}` }))} />
  <span class="grow"></span>
  <wa-button onclick={() => (brief = true)} disabled={!preview.data}><wa-icon slot="start" name="eye"></wa-icon> What it gets exactly</wa-button>
  <wa-button variant="brand" onclick={() => (library ? (library = false) : add(tab))} disabled={!preview.data}><wa-icon slot="start" name="plus"></wa-icon> Add</wa-button>
</div>

{#if preview.error}
  <ErrorNote error={preview.error} />
{:else if preview.data && map && project}
  <TokenBar preview={preview.data} />
  <div class="layout" class:library class:detail={!!selected}>
    {#if library}
      <Library project={data.id} preview={preview.data} bind:tab ondrag={(g) => (dragged = g)} onpick={(thing) => (giving = { thing })} onwrite={(k) => (writing = k)} onclose={() => (library = false)} />
    {/if}
    <Card flush>
      <PersonaMap {map} {who} {selected} dragging={!!dragged} onselect={select} onadd={add}
        ondrop={() => { if (dragged) giving = { thing: dragged }; dragged = null }} />
    </Card>
    {#if selected}
      {#key `${data.name}/${selected}`}
        <Detail id={selected} preview={preview.data} {project} projects={projects.data ?? []} onselect={(id) => (selected = id)} onmove={(thing, from) => (giving = { thing, from })} onclose={() => (selected = '')} />
      {/key}
    {/if}
  </div>
  {#if brief}<BriefDialog preview={preview.data} onclose={() => (brief = false)} />{/if}
  {#if giving}
    <GiveDialog giving={giving.thing} from={giving.from} persona={data.name} name={preview.data.persona.display_name} project={data.id} onclose={() => (giving = null)} />
  {/if}
  {#if writing}
    <ItemDialog id={0} kind={writing} project={data.id} onclose={() => (writing = null)}
      onsaved={(i) => (giving = { thing: { what: 'item', id: i.id, name: i.name, kind: i.kind, own: i.project_id > 0 } })} />
  {/if}
{:else}
  <wa-spinner></wa-spinner>
{/if}

<style>
  .layout {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: var(--uf-gap);
    align-items: start;
  }
  .layout.library {
    grid-template-columns: 19rem minmax(0, 1fr);
  }
  .layout.detail {
    grid-template-columns: minmax(0, 1fr) 26rem;
  }
  @media (max-width: 1000px) {
    .layout.library,
    .layout.detail {
      grid-template-columns: minmax(0, 1fr);
    }
  }
</style>
