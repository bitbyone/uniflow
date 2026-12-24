<script lang="ts">
  // What a persona may be given: dragged onto its map, or taken with +.
  import { createQuery } from '@tanstack/svelte-query'
  import { value } from '#lib/dom.ts'
  import { sourceName } from '#lib/knowledge.ts'
  import { usable } from '#lib/mcp.ts'
  import { q } from '#lib/queries.ts'
  import type { KnowledgeKind, PersonaPreview } from '#lib/types.ts'
  import IconButton from '#lib/ui/IconButton.svelte'
  import Side from '#lib/ui/Side.svelte'
  import Tabs from '#lib/ui/Tabs.svelte'
  import type { Giving } from './give.ts'

  let { project, preview, tab = $bindable(), ondrag, onpick, onwrite, onclose }: {
    project: number
    preview: PersonaPreview
    tab: KnowledgeKind | 'mcp'
    ondrag: (g: Giving | null) => void
    onpick: (g: Giving) => void
    onwrite: (kind: KnowledgeKind) => void
    onclose: () => void
  } = $props()

  const registry = createQuery(() => q.knowledge())
  const servers = createQuery(() => q.mcp())
  let search = $state('')

  const visible = (p: number) => p === 0 || p === project
  const matches = (...texts: string[]) => texts.join(' ').toLowerCase().includes(search.trim().toLowerCase())
  const items = $derived((registry.data?.items ?? []).filter((i) => i.kind === tab && visible(i.project_id) && matches(i.name, i.description)))
  const groups = $derived([
    ...(registry.data?.sources ?? []).filter((s) => s.kind === tab && visible(s.project_id)).map((s) => ({
      name: sourceName(s), all: { what: 'source', id: s.id, name: `all of ${sourceName(s)}`, kind: s.kind, own: s.project_id > 0 } as Giving, items: items.filter((i) => i.source_id === s.id) })),
    { name: 'Written in uniflow', all: undefined, items: items.filter((i) => !i.source_id) },
  ].filter((g) => g.items.length))
  const shownServers = $derived((servers.data?.servers ?? []).filter((s) => visible(s.project_id) && matches(s.name, s.url)))

  const has = (g: Giving) => (g.what === 'item' && preview.knowledge.some((c) => c.item_id === g.id)) || (g.what === 'server' && preview.mcp.some((c) => c.server_id === g.id))
  function drag(e: DragEvent, g: Giving) {
    e.dataTransfer?.setData('text/plain', g.name)
    ondrag(g)
  }
</script>

{#snippet row(g: Giving, about: string, head = false)}
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="item" class:head draggable="true" ondragstart={(e) => drag(e, g)} ondragend={() => ondrag(null)}>
    <span class="grip quiet"><wa-icon name="grip-vertical"></wa-icon></span>
    <div class="grow">
      <b class="cut">{head ? about : g.name}</b>
      {#if !head && about}<span class="quiet tiny cut">{about}</span>{/if}
    </div>
    {#if has(g)}<wa-icon class="ok" name="check" label="It has it"></wa-icon>{/if}
    <IconButton icon="plus" label="Give {g.name}" onclick={() => onpick(g)} />
  </div>
{/snippet}

<Side title="Library" {onclose}>
  <Tabs small value={tab} onpick={(k) => (tab = k as typeof tab)} tabs={[{ label: 'Skills', value: 'skill' }, { label: 'Documents', value: 'doc' }, { label: 'MCP', value: 'mcp' }]} />
  <wa-input size="s" placeholder="Search" with-clear value={search} oninput={(e: Event) => (search = value(e))}>
    <wa-icon slot="start" name="magnifying-glass"></wa-icon>
  </wa-input>
  <div class="items">
    {#if tab === 'mcp'}
      {#each shownServers as s (s.id)}
        {@render row({ what: 'server', id: s.id, name: s.name, own: s.project_id > 0 }, `${s.tools.filter(usable).length} tools allowed`)}
      {:else}<p class="quiet">{search ? 'Nothing matches.' : 'No MCP servers yet.'}</p>{/each}
    {:else}
      {#each groups as g (g.name)}
        {#if g.all}{@render row(g.all, g.name, true)}{:else}<div class="item head"><b>{g.name}</b></div>{/if}
        {#each g.items as i (i.id)}{@render row({ what: 'item', id: i.id, name: i.name, kind: i.kind, own: i.project_id > 0 }, i.description)}{/each}
      {:else}<p class="quiet">{search ? 'Nothing matches.' : tab === 'skill' ? 'No skills yet.' : 'No documents yet.'}</p>{/each}
    {/if}
  </div>
  {#snippet foot()}
    {#if tab !== 'mcp'}<wa-button size="s" onclick={() => onwrite(tab as KnowledgeKind)}><wa-icon slot="start" name="pen"></wa-icon> Write one</wa-button>{/if}
    <wa-button size="s" appearance="plain" href="/projects/{project}/knowledge{tab === 'mcp' ? '?kind=mcp' : ''}">{tab === 'mcp' ? 'Add a server' : 'Add a repository'}</wa-button>
  {/snippet}
</Side>

<style>
  .item {
    display: flex;
    align-items: center;
    gap: var(--wa-space-xs);
    padding-block: 4px;
    border-top: 1px solid var(--uf-line);
    font-size: var(--wa-font-size-s);
  }
  .item[draggable] {
    cursor: grab;
  }
  .item.head {
    min-height: var(--uf-control);
  }
  .item.head b {
    font-weight: var(--wa-font-weight-heading);
  }
  .cut {
    display: block;
  }
  b {
    font-weight: var(--wa-font-weight-semibold);
  }
  .grip {
    font-size: var(--uf-icon-s);
    opacity: 0.6;
  }
  @media (max-width: 1000px) {
    .grip {
      display: none;
    }
  }
</style>
