<script lang="ts">
  // The skills, documents and MCP servers there are, and whom they are given to: drag
  // one onto a persona or a team, or give it by its menu. For every project
  // (project 0), or as one project sees them.
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { page } from '$app/state'
  import { api } from '#lib/api.ts'
  import { value } from '#lib/dom.ts'
  import { kindIcon, sourceName, thingKey, type Gift, type Target, type Thing as Given } from '#lib/knowledge.ts'
  import { waiting } from '#lib/mcp.ts'
  import { q } from '#lib/queries.ts'
  import type { Assignment, Item, KnowledgeKind, Source } from '#lib/types.ts'
  import Card from '#lib/ui/Card.svelte'
  import Empty from '#lib/ui/Empty.svelte'
  import ErrorNote from '#lib/ui/ErrorNote.svelte'
  import IconButton from '#lib/ui/IconButton.svelte'
  import Tabs from '#lib/ui/Tabs.svelte'
  import GiveMenu from './GiveMenu.svelte'
  import ItemDialog from './ItemDialog.svelte'
  import Servers from './Servers.svelte'
  import SourceDialog from './SourceDialog.svelte'
  import Targets from './Targets.svelte'
  import Thing from './Thing.svelte'
  import UpdateDialog from './UpdateDialog.svelte'

  let { project = 0, targets }: { project?: number; targets: Target[] } = $props()

  const registry = createQuery(() => q.knowledge())
  const servers = createQuery(() => q.mcp())
  // The sign-in to an MCP server comes back to its tab.
  let tab = $state<KnowledgeKind | 'mcp'>(page.url.searchParams.get('kind') === 'mcp' ? 'mcp' : 'skill')
  const kind = $derived(tab === 'mcp' ? 'skill' : tab)
  let search = $state('')

  const visible = (p: number) => p === 0 || p === project
  const sources = $derived((registry.data?.sources ?? []).filter((s) => visible(s.project_id)))
  const items = $derived((registry.data?.items ?? []).filter((i) => visible(i.project_id)))
  const found = $derived(items.filter((i) => i.kind === kind && `${i.name} ${i.description}`.toLowerCase().includes(search.trim().toLowerCase())))
  // The project's own first.
  const shownSources = $derived(sources.filter((s) => s.kind === kind).sort((a, b) => b.project_id - a.project_id || a.id - b.id))
  const written = $derived(found.filter((i) => !i.source_id))
  const updates = $derived((k: KnowledgeKind | 'mcp') =>
    k === 'mcp' ? (servers.data?.servers ?? []).filter((s) => visible(s.project_id) && waiting(s)).length : sources.filter((s) => s.kind === k && s.update).length)

  let adding = $state(false)
  let opened = $state<{ id: number; kind: KnowledgeKind } | null>(null)
  let updating = $state(0)
  const updatingSource = $derived(sources.find((s) => s.id === updating))

  let dragged = $state<Given | null>(null)
  const drag = (t: Given) => (e: DragEvent) => {
    e.stopPropagation()
    e.dataTransfer?.setData('text/plain', thingKey(t))
    dragged = t
  }

  // One mutation for every small action, so that one place shows what
  // failed.
  const act = createMutation(() => ({ mutationFn: (f: () => Promise<unknown>) => f() }))
  const busy = createMutation(() => ({ mutationFn: (id: number) => api.checkSource(id) }))
  const error = $derived(act.error ?? busy.error ?? registry.error)

  function remove(name: string, f: () => Promise<void>) {
    if (confirm(`Remove ${name}? Whoever it is given to loses it, from their next run on.`)) act.mutate(f)
  }
  const give = (t: Given, to: Target, always = false) =>
    act.mutate(() => api.assign({ item_id: t.item_id, source_id: t.source_id, persona: to.persona, project_id: to.project_id, always }))
  function drop(to: Target) {
    if (dragged && !given(dragged).some((a) => a.persona === to.persona && a.project_id === to.project_id)) give(dragged, to)
    dragged = null
  }
  const given = (t: Given): Assignment[] => (registry.data?.assignments ?? []).filter((a) => a.item_id === t.item_id && a.source_id === t.source_id)

  const gifts = $derived((registry.data?.assignments ?? []).flatMap((a): Gift[] => {
    const i = items.find((i) => i.id === a.item_id)
    if (i) return i.kind === kind ? [{ ...a, name: i.name, about: i.description }] : []
    const s = sources.find((s) => s.id === a.source_id)
    if (s?.kind !== kind) return []
    return [{ ...a, name: `all of ${sourceName(s)}`, about: `${items.filter((i) => i.source_id === s.id).length} items, and those added to it later` }]
  }))
  function always(g: Gift) {
    const a = registry.data?.assignments?.find((a) => a.id === g.id)
    if (a) act.mutate(() => api.assign({ ...a, always: !a.always }))
  }

  const itemThing = (i: Item): Given => ({ item_id: i.id, source_id: 0 })
  const sourceThing = (s: Source): Given => ({ item_id: 0, source_id: s.id })
</script>

{#snippet row(i: Item)}
  <Thing name={i.name} about={i.description ? about : undefined} ondrag={drag(itemThing(i))} ondragend={() => (dragged = null)}>
    <IconButton icon={i.source_id ? 'eye' : 'pen'} label={i.source_id ? 'Show' : 'Edit'} onclick={() => (opened = { id: i.id, kind: i.kind })} />
    <GiveMenu {targets} ongive={(to) => give(itemThing(i), to)} />
    {#if !i.source_id}
      {#if i.project_id}<IconButton icon="globe" label="Make global: every project sees it then" onclick={() => act.mutate(() => api.shareItem(i.id))} />{/if}
      <IconButton icon="trash" label="Remove" onclick={() => remove(i.name, () => api.removeItem(i.id))} />
    {/if}
  </Thing>
  {#snippet about()}{i.description}{/snippet}
{/snippet}

<div class="row tight">
  <Tabs value={tab} onpick={(k) => (tab = k as typeof tab)} tabs={[
    { label: 'Skills', value: 'skill', waiting: updates('skill') },
    { label: 'Documents', value: 'doc', waiting: updates('doc') },
    { label: 'MCP servers', value: 'mcp', waiting: updates('mcp') },
  ]} />
  <span class="grow"></span>
  <wa-input class="search" placeholder="Search" with-clear value={search} oninput={(e: Event) => (search = value(e))}>
    <wa-icon slot="start" name="magnifying-glass"></wa-icon>
  </wa-input>
  {#if tab === 'mcp'}
    <wa-button variant="brand" onclick={() => (adding = true)}><wa-icon slot="start" name="plus"></wa-icon> Add server</wa-button>
  {:else}
    <wa-button onclick={() => (opened = { id: 0, kind })}><wa-icon slot="start" name="pen"></wa-icon> {kind === 'skill' ? 'Write a skill' : 'Write a document'}</wa-button>
    <wa-button variant="brand" onclick={() => (adding = true)}><wa-icon slot="start" name="plus"></wa-icon> Add repository</wa-button>
  {/if}
</div>

<ErrorNote {error} />

{#if tab === 'mcp'}
  <Servers {project} {targets} {search} bind:adding />
{:else}
  <div class="beside">
    <div class="stack">
      {#each shownSources as s (s.id)}
        {@const its = found.filter((i) => i.source_id === s.id)}
        <Card flush>
          <Thing name={sourceName(s)} head ondrag={drag(sourceThing(s))} ondragend={() => (dragged = null)}>
            {#snippet about()}
              {s.ref || 'default branch'} · <code>{s.commit.slice(0, 7)}</code> · checked <wa-relative-time date={s.checked_at} sync></wa-relative-time>
            {/snippet}
            {#if project && s.project_id}<span class="tag">this project</span>{/if}
            {#if s.update}<wa-button size="s" variant="brand" onclick={() => (updating = s.id)}>Review update</wa-button>{/if}
            <IconButton icon="rotate" label="Check now" loading={busy.isPending && busy.variables === s.id} onclick={() => busy.mutate(s.id)} />
            <GiveMenu {targets} ongive={(to) => give(sourceThing(s), to)} />
            {#if s.project_id}<IconButton icon="globe" label="Make global: every project sees it then" onclick={() => act.mutate(() => api.shareSource(s.id))} />{/if}
            <IconButton icon="trash" label="Remove" onclick={() => remove(sourceName(s), () => api.removeSource(s.id))} />
          </Thing>
          {#if s.error}<div class="note"><ErrorNote error="The last check failed, runs get what was read before: {s.error}" /></div>{/if}
          <div class="items">
            {#each its as i (i.id)}{@render row(i)}{:else}<p class="note quiet small">{search ? 'Nothing here matches.' : 'Nothing was found in it.'}</p>{/each}
          </div>
          {#if s.skipped?.length}
            <wa-details appearance="plain" class="note small" summary="{s.skipped.length} left out">
              {#each s.skipped as line (line)}<div class="quiet">{line}</div>{/each}
            </wa-details>
          {/if}
        </Card>
      {/each}
      {#if written.length}
        <Card title="Written in uniflow" flush>{#each written as i (i.id)}{@render row(i)}{/each}</Card>
      {/if}
      {#if registry.data && !shownSources.length && !written.length}
        <Card>
          <Empty icon={kindIcon[kind]}>
            {#if search}Nothing matches.{:else if kind === 'skill'}No skills yet. Add a repository that has some, or write one.{:else}No documents yet. Add a repository with markdown files, or write one.{/if}
          </Empty>
        </Card>
      {/if}
    </div>

    <aside>
      <Targets {targets} {project} {gifts} icon={kindIcon[kind]} hint={kind === 'skill' ? 'Drop skills here' : 'Drop documents here'} dragging={!!dragged} ondrop={drop}
        onremove={(g) => act.mutate(() => api.unassign(g.id))} onalways={kind === 'doc' ? always : undefined} />
    </aside>
  </div>
{/if}

{#if adding && tab !== 'mcp'}<SourceDialog {kind} {project} onclose={() => (adding = false)} />{/if}
{#if opened}<ItemDialog id={opened.id} kind={opened.kind} {project} onclose={() => (opened = null)} />{/if}
{#if updatingSource}<UpdateDialog source={updatingSource} onclose={() => (updating = 0)} />{/if}

<style>
  .search {
    width: 14rem;
  }
  .items {
    max-height: 32rem;
    overflow-y: auto;
  }
  .note {
    padding: var(--wa-space-2xs) var(--uf-card-pad) var(--wa-space-s);
  }
  @media (max-width: 700px) {
    .search {
      width: 100%;
    }
  }
</style>
