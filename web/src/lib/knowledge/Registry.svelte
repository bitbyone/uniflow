<script lang="ts">
  // The skills, documents and MCP servers there are, and whom they are given to: drag
  // one onto a persona or a team, or give it by its menu. For every project
  // (project 0), or as one project sees them.
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { page } from '$app/state'
  import { api } from '#lib/api.ts'
  import { value } from '#lib/dom.ts'
  import { kindIcon, sourceName, thingKey, type Gift, type Target, type Thing } from '#lib/knowledge.ts'
  import { waiting } from '#lib/mcp.ts'
  import { q } from '#lib/queries.ts'
  import type { Assignment, Item, KnowledgeKind, Source } from '#lib/types.ts'
  import ItemDialog from './ItemDialog.svelte'
  import Servers from './Servers.svelte'
  import SourceDialog from './SourceDialog.svelte'
  import Targets from './Targets.svelte'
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

  let dragged = $state<Thing | null>(null)
  const drag = (t: Thing) => (e: DragEvent) => {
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
  const give = (t: Thing, to: Target, always = false) =>
    act.mutate(() => api.assign({ item_id: t.item_id, source_id: t.source_id, persona: to.persona, project_id: to.project_id, always }))
  function drop(to: Target) {
    if (dragged && !given(dragged).some((a) => a.persona === to.persona && a.project_id === to.project_id)) give(dragged, to)
    dragged = null
  }
  const given = (t: Thing): Assignment[] => (registry.data?.assignments ?? []).filter((a) => a.item_id === t.item_id && a.source_id === t.source_id)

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

  // Giving by the menu, for a keyboard or a phone.
  function picked(t: Thing, e: Event) {
    const to = targets[Number((e as CustomEvent<{ item: { value: string } }>).detail.item.value)]
    if (to) give(t, to)
  }
  const itemThing = (i: Item): Thing => ({ item_id: i.id, source_id: 0 })
  const sourceThing = (s: Source): Thing => ({ item_id: 0, source_id: s.id })
</script>

{#snippet menu(t: Thing)}
  <wa-dropdown onwa-select={(e: Event) => picked(t, e)}>
    <wa-button slot="trigger" size="s" appearance="plain"><wa-icon name="users" label="Give to"></wa-icon></wa-button>
    {#each targets as to, i (`${to.persona}/${to.project_id}`)}
      <wa-dropdown-item value={String(i)}>{to.icon} {to.name}</wa-dropdown-item>
    {/each}
  </wa-dropdown>
{/snippet}

{#snippet row(i: Item)}
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="item" draggable="true" ondragstart={drag(itemThing(i))} ondragend={() => (dragged = null)}>
    <span class="grip"><wa-icon name="grip-vertical"></wa-icon></span>
    <div class="grow about">
      <b>{i.name}</b>
      {#if i.description}<span class="quiet">{i.description}</span>{/if}
    </div>
    <wa-button size="s" appearance="plain" onclick={() => (opened = { id: i.id, kind: i.kind })}>
      <wa-icon name={i.source_id ? 'eye' : 'pen'} label={i.source_id ? 'Show' : 'Edit'}></wa-icon>
    </wa-button>
    {@render menu(itemThing(i))}
    {#if !i.source_id}
      {#if i.project_id}
        <wa-button size="s" appearance="plain" title="Every project sees it then" onclick={() => act.mutate(() => api.shareItem(i.id))}>
          <wa-icon slot="start" name="globe"></wa-icon> Make global
        </wa-button>
      {/if}
      <wa-button size="s" appearance="plain" onclick={() => remove(i.name, () => api.removeItem(i.id))}>
        <wa-icon name="trash" label="Remove"></wa-icon>
      </wa-button>
    {/if}
  </div>
{/snippet}

<div class="bar">
  <nav>
    {#each [['skill', 'Skills', kindIcon.skill], ['doc', 'Knowledge base', kindIcon.doc], ['mcp', 'MCP servers', 'plug']] as const as [k, label, icon] (k)}
      <button class:active={tab === k} onclick={() => (tab = k)}>
        <wa-icon name={icon}></wa-icon> {label}
        {#if updates(k)}<wa-badge variant="warning" pill>{updates(k)}</wa-badge>{/if}
      </button>
    {/each}
  </nav>
  <wa-input size="s" class="search" placeholder="Search" with-clear value={search} oninput={(e: Event) => (search = value(e))}></wa-input>
  <span class="grow"></span>
  {#if tab === 'mcp'}
    <wa-button size="s" variant="brand" onclick={() => (adding = true)}><wa-icon slot="start" name="plus"></wa-icon> Add server</wa-button>
  {:else}
  <wa-button size="s" onclick={() => (opened = { id: 0, kind })}><wa-icon slot="start" name="pen"></wa-icon> {kind === 'skill' ? 'Write a skill' : 'Write a document'}</wa-button>
  <wa-button size="s" variant="brand" onclick={() => (adding = true)}><wa-icon slot="start" name="plus"></wa-icon> Add repository</wa-button>
  {/if}
</div>

{#if error}<wa-callout variant="danger" size="s">{error.message}</wa-callout>{/if}

{#if tab === 'mcp'}
<Servers {project} {targets} {search} bind:adding />
{:else}
<div class="layout">
  <div class="library">
    {#each shownSources as s (s.id)}
      {@const its = found.filter((i) => i.source_id === s.id)}
      <section class="panel">
        <!-- svelte-ignore a11y_no_static_element_interactions -->
        <div class="item head" draggable="true" ondragstart={drag(sourceThing(s))} ondragend={() => (dragged = null)}>
          <span class="grip"><wa-icon name="grip-vertical"></wa-icon></span>
          <div class="grow about">
            <b>{sourceName(s)}</b>
            <span class="quiet">
              {s.ref || 'default branch'} · <code>{s.commit.slice(0, 7)}</code> · checked <wa-relative-time date={s.checked_at} sync></wa-relative-time>
            </span>
          </div>
          {#if project && s.project_id}<wa-tag size="s">this project</wa-tag>{/if}
          {#if s.update}
            <wa-button size="s" variant="warning" onclick={() => (updating = s.id)}>Update available</wa-button>
          {/if}
          <wa-button size="s" appearance="plain" loading={busy.isPending && busy.variables === s.id} onclick={() => busy.mutate(s.id)}>
            <wa-icon name="rotate" label="Check now"></wa-icon>
          </wa-button>
          {@render menu(sourceThing(s))}
          {#if s.project_id}
            <wa-button size="s" appearance="plain" title="Every project sees it then" onclick={() => act.mutate(() => api.shareSource(s.id))}>
              <wa-icon slot="start" name="globe"></wa-icon> Make global
            </wa-button>
          {/if}
          <wa-button size="s" appearance="plain" onclick={() => remove(sourceName(s), () => api.removeSource(s.id))}>
            <wa-icon name="trash" label="Remove"></wa-icon>
          </wa-button>
        </div>
        {#if s.error}
          <wa-callout variant="danger" size="s"><wa-icon slot="icon" name="triangle-exclamation"></wa-icon>The last check failed, runs get what was read before: {s.error}</wa-callout>
        {/if}
        <div class="items">
          {#each its as i (i.id)}{@render row(i)}{:else}<p class="quiet">{search ? 'Nothing here matches.' : 'Nothing was found in it.'}</p>{/each}
        </div>
        {#if s.skipped?.length}
          <wa-details class="skipped" summary="{s.skipped.length} left out">
            {#each s.skipped as line (line)}<div class="quiet">{line}</div>{/each}
          </wa-details>
        {/if}
      </section>
    {/each}
    {#if written.length}
      <section class="panel">
        <h2>Written in uniflow</h2>
        <div class="items">{#each written as i (i.id)}{@render row(i)}{/each}</div>
      </section>
    {/if}
    {#if registry.data && !shownSources.length && !written.length}
      <section class="panel quiet">
        {#if search}Nothing matches.{:else if kind === 'skill'}No skills yet. Add a repository that has some, or write one.{:else}No documents yet. Add a repository with markdown files, or write one.{/if}
      </section>
    {/if}
  </div>

  <Targets {targets} {project} {gifts} icon={kindIcon[kind]} hint={kind === 'skill' ? 'Drop skills here' : 'Drop documents here'} dragging={!!dragged} ondrop={drop}
    onremove={(g) => act.mutate(() => api.unassign(g.id))} onalways={kind === 'doc' ? always : undefined} />
</div>
{/if}

{#if adding && tab !== 'mcp'}<SourceDialog {kind} {project} onclose={() => (adding = false)} />{/if}
{#if opened}<ItemDialog id={opened.id} kind={opened.kind} {project} onclose={() => (opened = null)} />{/if}
{#if updatingSource}<UpdateDialog source={updatingSource} onclose={() => (updating = 0)} />{/if}

<style>
  .bar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-xs);
    margin-bottom: var(--wa-space-m);
  }
  nav {
    display: flex;
    flex-wrap: wrap;
    gap: var(--wa-space-2xs);
  }
  nav button {
    display: flex;
    align-items: center;
    gap: var(--wa-space-xs);
    padding: var(--wa-space-xs) var(--wa-space-s);
    font: inherit;
    color: var(--wa-color-text-quiet);
    background: none;
    border: none;
    border-radius: var(--wa-border-radius-m);
    cursor: pointer;
  }
  nav button > * {
    margin: 0;
  }
  nav button.active {
    color: var(--wa-color-text-normal);
    background: var(--wa-color-neutral-fill-quiet);
    font-weight: var(--wa-font-weight-semibold);
  }
  .search {
    width: 14rem;
  }
  .grow {
    flex: 1;
  }
  .layout {
    display: grid;
    grid-template-columns: minmax(0, 3fr) minmax(0, 2fr);
    gap: var(--wa-space-m);
    align-items: start;
  }
  .library {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-m);
  }
  .item {
    display: flex;
    align-items: center;
    gap: var(--wa-space-xs);
    padding: var(--wa-space-2xs) 0;
    cursor: grab;
  }
  .items {
    max-height: 32rem;
    overflow-y: auto;
  }
  .items .item {
    border-top: 1px solid var(--wa-color-surface-border);
  }
  .items p {
    margin: 0;
  }
  .grip {
    color: var(--wa-color-text-quiet);
  }
  .about {
    display: flex;
    flex-direction: column;
    min-width: 0;
  }
  .about b {
    overflow-wrap: anywhere;
  }
  .items .about .quiet {
    font-size: var(--wa-font-size-s);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .head .quiet {
    font-size: var(--wa-font-size-s);
  }
  .skipped {
    margin-top: var(--wa-space-xs);
    font-size: var(--wa-font-size-s);
  }
  @media (max-width: 900px) {
    .layout {
      grid-template-columns: minmax(0, 1fr);
    }
  }
  /* A phone: things are given by their menu, and a source's buttons go
     under its name. */
  @media (max-width: 700px) {
    .grip {
      display: none;
    }
    .head {
      flex-wrap: wrap;
    }
    .head .about {
      flex-basis: 100%;
    }
    .search {
      width: 100%;
    }
  }
</style>
