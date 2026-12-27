<script lang="ts">
  // All the blocks there are for every project (project 0), or as one
  // project sees them: its own, and the company's, which it can turn off.
  // Here they are made; the lists say who gets them.
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { SvelteSet } from 'svelte/reactivity'
  import { goto } from '$app/navigation'
  import { page } from '$app/state'
  import { api } from '#lib/api.ts'
  import { value } from '#lib/dom.ts'
  import FolderDialog from '#lib/knowledge/FolderDialog.svelte'
  import ItemDialog from '#lib/knowledge/ItemDialog.svelte'
  import ServerDialog from '#lib/knowledge/ServerDialog.svelte'
  import SourceDialog from '#lib/knowledge/SourceDialog.svelte'
  import ToolsDialog from '#lib/knowledge/ToolsDialog.svelte'
  import UpdateDialog from '#lib/knowledge/UpdateDialog.svelte'
  import { needsSignIn, waiting } from '#lib/mcp.ts'
  import { keys, q, queryClient } from '#lib/queries.ts'
  import type { Block, BlockAgent, BlockChange, BlockKind, KnowledgeKind, MCPServer } from '#lib/types.ts'
  import Card from '#lib/ui/Card.svelte'
  import { confirmed } from '#lib/ui/confirm.svelte.ts'
  import Empty from '#lib/ui/Empty.svelte'
  import ErrorNote from '#lib/ui/ErrorNote.svelte'
  import AddDialog from './AddDialog.svelte'
  import BlockDialog from './BlockDialog.svelte'
  import { Blocks, kindIcon, kindName, newBlock, type Written } from './blocks.ts'
  import KindChips from './KindChips.svelte'
  import { placed } from './placeholders.ts'
  import { found, gives, things, what, type Thing } from './things.ts'
  import WriteDialog from './WriteDialog.svelte'

  let { project = 0 }: { project?: number } = $props()

  const layout = createQuery(() => q.blocks())
  const personas = createQuery(() => q.personas())
  const projects = createQuery(() => q.projects())
  const registry = createQuery(() => q.knowledge())
  const servers = createQuery(() => q.mcp())
  const agents = createQuery(() => q.agents())
  const names = $derived({ personas: personas.data ?? [], projects: projects.data ?? [] })
  const own = $derived({ persona: '', project_id: project })
  const bs = $derived(new Blocks(layout.data ?? { blocks: [], lists: [], overrides: [] }, own))
  const here = $derived(names.projects.find((p) => p.id === project))

  // The sign-in to an MCP server comes back with the server to go on with,
  // or what went wrong.
  const back = page.url.searchParams
  const refused = back.get('error') ?? ''
  let search = $state('')
  let kind = $state<BlockKind | ''>(back.get('kind') === 'mcp' ? 'mcp' : '')
  let choosing = $state(Number(back.get('server')) || 0)
  if (back.has('kind')) void goto(page.url.pathname, { replaceState: true })

  const all = $derived(things(bs, registry.data, servers.data?.servers))
  const shown = $derived(found(all, search, kind).map((f) => f.thing))
  const sections = $derived(project
    ? [{ id: project, title: `Of ${here?.room ? 'this room' : 'this project'}` }, { id: 0, title: 'From the company' }]
    : [{ id: 0, title: '' }])

  // Who gets a thing, and who of them lacks something it leads to.
  const gets = (a: BlockAgent, t: Thing) =>
    t.item ? a.items.includes(t.item.id)
      : t.source ? (registry.data?.items ?? []).some((i) => i.source_id === t.source!.id && a.items.includes(i.id))
        : t.server ? a.servers.includes(t.server.id) : a.blocks.includes(t.block.id)
  const seenAgents = $derived((agents.data ?? []).filter((a) => !project || a.project_id === project))
  const getting = (t: Thing) => seenAgents.filter((a) => gets(a, t))
  const lacking = (t: Thing) => seenAgents.filter((a) => a.links.some((l) => {
    const b = bs.block(l.block)
    return !l.gone && !!b && (l.from && t.source ? gives(b, t) || b.item_id > 0 && registry.data?.items?.find((i) => i.id === b.item_id)?.source_id === t.source.id : gives(b, t))
  }))
  const agentName = (a: BlockAgent) => `${names.personas.find((p) => p.name === a.persona)?.display_name ?? a.persona} in ${names.projects.find((p) => p.id === a.project_id)?.name ?? a.project_id}`

  // The company's blocks that bring a thing to the project, which it may
  // turn off for its team.
  const brings = (t: Thing) => (project && !t.project_id ? bs.all.filter((b) => !b.project_id && gives(b, t)
    && bs.usedIn(b.id, names).length > 0 && !(t.item && b.source_id > 0)).map((b) => b.id) : [])
  const isOff = (t: Thing) => { const ids = brings(t); return ids.length > 0 && ids.every((id) => bs.override(id)?.off) }

  const opened = new SvelteSet<string>()
  const act = createMutation(() => ({ mutationFn: (f: () => Promise<unknown>) => f() }))
  const signIn = createMutation(() => ({ mutationFn: (id: number) => api.signInToMCP(id), onSuccess: ({ url }) => location.assign(url) }))
  const change = createMutation(() => ({
    mutationFn: (c: BlockChange) => api.changeBlocks(c),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: keys.blocks }),
  }))
  const apply = (c: BlockChange, then?: () => void) => change.mutate(c, { onSuccess: () => then?.() })
  const error = $derived(act.error ?? signIn.error ?? registry.error ?? servers.error ?? layout.error)

  // What a dialog is open for.
  let editing = $state<Block | null>(null)
  let writing = $state<{ kind: 'text' | 'group'; into?: number } | null>(null)
  // The group something is added to.
  let filling = $state(0)
  let item = $state<{ id: number; kind: KnowledgeKind } | null>(null)
  let folder = $state<{ id: number } | null>(null)
  let addingSkills = $state(false)
  let addingServer = $state(false)
  let editingServer = $state(0)
  let updating = $state(0)
  const sourceOf = (id: number) => registry.data?.sources?.find((s) => s.id === id)
  const serverOf = (id: number) => servers.data?.servers?.find((s) => s.id === id)
  const updatingSource = $derived(sourceOf(updating))
  const choosingServer = $derived(serverOf(choosing))
  const serverEdited = $derived(serverOf(editingServer))

  type Do = 'open' | 'tools' | 'check' | 'company' | 'off' | 'on' | 'remove'
  const mine = (t: Thing) => t.project_id === project
  const doIcons: Record<Do, string> = { open: 'pen', tools: 'screwdriver-wrench', check: 'rotate', company: 'building', off: 'eye-slash', on: 'eye', remove: 'trash' }
  const doIcon = (a: Do, t: Thing) => (a === 'open' && (!mine(t) || t.item?.source_id) ? 'eye' : doIcons[a])
  function acts(t: Thing): [Do, string][] {
    const out: [Do, string][] = []
    if (mine(t)) out.push(['open', t.item?.source_id ? 'Show' : t.source ? (t.kind === 'doc' ? 'Name and purpose' : 'Show its skills') : 'Edit'])
    else out.push(['open', 'Show'])
    if (t.server && mine(t)) out.push(['tools', 'Choose tools'])
    if ((t.server || t.source) && mine(t)) out.push(['check', 'Check now'])
    if (brings(t).length) out.push(isOff(t) ? ['on', 'Turn on here'] : ['off', 'Turn off here'])
    if (project && mine(t) && !t.item?.source_id) out.push(['company', 'Make it the company\'s'])
    if (mine(t) && !t.item?.source_id) out.push(['remove', 'Remove'])
    return out
  }
  function open(t: Thing) {
    if (t.server) {
      if (!mine(t)) choosing = t.server.id
      else editingServer = t.server.id
    } else if (t.item) item = { id: t.item.id, kind: t.item.kind }
    else if (t.source) {
      if (t.kind === 'doc' && mine(t)) folder = { id: t.source.id }
      else toggle(t.key)
    } else editing = t.block
  }
  const toggle = (key: string) => (opened.has(key) ? opened.delete(key) : opened.add(key))
  // The texts that name a thing, which would name nothing.
  const namedIn = (t: Thing) => {
    const name = t.name.replace(/\.md$/, '')
    const at = new RegExp(`@${name.replace(/[.*+?^$()|[\]\\{}]/g, '\\$&')}(?![\\p{L}\\p{N}_-])`, 'u')
    const says = (text: string) => (t.server ? placed(text).some((p) => p.key.startsWith(`mcp.${t.server!.id}.`)) : at.test(text))
    return bs.all.filter((b) => b.kind === 'text' && says(b.text)).map((b) => b.name)
  }
  async function run(a: Do, t: Thing) {
    switch (a) {
      case 'open':
        return open(t)
      case 'tools':
        choosing = t.server!.id
        return
      case 'check':
        return act.mutate(() => (t.server ? api.checkMCP(t.server.id) : api.checkSource(t.source!.id)))
      case 'off':
      case 'on':
        return apply({ overrides: brings(t).map((id) => ({ ...own, block_id: id, off: a === 'off', replacement: bs.override(id)?.replacement ?? 0 })) })
      case 'company':
        if (t.block.id > 0) {
          if (!(await confirmed({ title: `Make ${t.name} the company's?`, lines: ['Every project can use it then, with all it holds and names.'], label: 'Make it the company\'s' }))) return
          return act.mutate(() => api.shareBlock(t.block.id))
        }
        return act.mutate(() => (t.server ? api.shareMCP(t.server.id) : t.source ? api.shareSource(t.source.id) : api.shareItem(t.item!.id)))
      case 'remove': {
        const used = t.block.id > 0 ? bs.usedIn(t.block.id, names) : []
        const named = namedIn(t)
        const lines = [used.length ? `It is in ${used.join(', ')}.` : '', named.length ? `${named.join(', ')} ${named.length === 1 ? 'names' : 'name'} it.` : '',
          getting(t).length ? 'Whoever gets it loses it, from their next run on.' : '']
        if (!(await confirmed({ title: `Remove ${t.name}?`, lines, label: 'Remove', danger: true }))) return
        if (t.block.id > 0) return apply({ delete: [t.block.id] })
        return act.mutate(() => (t.server ? api.removeMCP(t.server.id) : t.source ? api.removeSource(t.source.id) : api.removeItem(t.item!.id)))
      }
    }
  }

  function make(e: CustomEvent<{ item: { value: string } }>) {
    switch (e.detail.item.value) {
      case 'text':
      case 'group':
        writing = { kind: e.detail.item.value }
        return
      case 'doc':
      case 'skill':
        item = { id: 0, kind: e.detail.item.value }
        return
      case 'folder':
        folder = { id: 0 }
        return
      case 'skills':
        addingSkills = true
        return
      case 'mcp':
        addingServer = true
    }
  }
  function written(w: Written) {
    if (!writing) return
    const b = newBlock(writing.kind, project, { ...w, library: writing.into ? w.library : true })
    if (writing.into) place(writing.into, b, () => (writing = null))
    else apply({ blocks: [b] }, () => (writing = null))
  }
  let note = $state('')
  function place(group: number, b: Block, then?: () => void) {
    const c = bs.insert(group, b)
    note = typeof c === 'string' ? c : ''
    if (typeof c !== 'string') apply(c, then)
  }
  // What a group holds, changed in place.
  const inGroup = (id: number, t: Thing) => (bs.block(id)?.blocks ?? []).some((k) => { const b = bs.block(k); return !!b && gives(b, t) })
  function regroup(a: string, group: number, id: number, i: number) {
    const now = bs.items(group)
    if (a === 'out') return apply(bs.set(group, now.filter((k) => k !== id)))
    const c = bs.move(id, group, group, a === 'up' ? i - 1 : i + 2)
    if (typeof c !== 'string') apply(c)
  }
  const thingOf = (b: Block) => all.find((t) => t.block.id === b.id || (b.item_id > 0 && t.item?.id === b.item_id) || (b.source_id > 0 && t.source?.id === b.source_id) || (b.server_id > 0 && t.server?.id === b.server_id))
  function added(s: MCPServer) {
    if (!needsSignIn(s)) choosing = s.id
  }
  const inside = (t: Thing) => all.filter((x) => x.item && x.item.source_id === t.source?.id)
</script>

{#snippet row(t: Thing, deep: boolean)}
  {@const lack = lacking(t)}
  {@const who = getting(t)}
  {@const off = isOff(t)}
  <div class={['row', { off }]}>
    <span class="icon" title={what(t)}><wa-icon name={t.icon}></wa-icon></span>
    <button type="button" class="name" onclick={() => ((t.source || t.kind === 'group') && !deep ? toggle(t.key) : open(t))} aria-expanded={t.source || t.kind === 'group' ? opened.has(t.key) : undefined}>
      <b class="anywhere">{t.name}</b>
      <span class="sub">{off ? 'Turned off here' : `${what(t)}${t.about ? ` · ${t.about}` : ''}`}</span>
    </button>
    <span class="tags">
      {#if t.source?.update && mine(t)}<wa-button size="s" variant="brand" onclick={() => (updating = t.source!.id)}>Review update</wa-button>{/if}
      {#if t.server && needsSignIn(t.server) && mine(t)}
        <wa-button size="s" variant="brand" loading={signIn.isPending} onclick={() => signIn.mutate(t.server!.id)}><wa-icon slot="start" name="key"></wa-icon> Sign in</wa-button>
      {:else if t.server && waiting(t.server) && mine(t)}
        <wa-button size="s" variant="brand" onclick={() => (choosing = t.server!.id)}>Choose tools</wa-button>
      {/if}
      {#if lack.length}
        <a class="tag warn" href="/projects/{lack[0]!.project_id}/team/{encodeURIComponent(lack[0]!.persona)}" title="It leads to something they do not get: {lack.map(agentName).join(', ')}">
          misses something{lack.length === 1 ? ` in ${agentName(lack[0]!)}` : ` in ${lack.length} places`}
        </a>
      {/if}
      {#if !deep}<span class="tag" title={who.map(agentName).join(', ')}>{who.length ? `${who.length} ${who.length === 1 ? 'agent' : 'agents'}` : 'no one gets it'}</span>{/if}
    </span>
    <wa-dropdown placement="bottom-end" onwa-select={(e: CustomEvent<{ item: { value: string } }>) => run(e.detail.item.value as Do, t)}>
      <wa-button slot="trigger" size="s" appearance="plain" title="What to do with {t.name}"><wa-icon name="ellipsis" label="What to do with {t.name}"></wa-icon></wa-button>
      {#each acts(t) as [a, label] (a)}<wa-dropdown-item value={a} variant={a === 'remove' ? 'danger' : undefined}><wa-icon slot="icon" name={doIcon(a, t)}></wa-icon>{label}</wa-dropdown-item>{/each}
    </wa-dropdown>
  </div>
{/snippet}

<div class="top">
  <wa-input class="search" placeholder="Search blocks" aria-label="Search blocks" with-clear value={search} oninput={(e: Event) => (search = value(e))}>
    <wa-icon slot="start" name="magnifying-glass"></wa-icon>
  </wa-input>
  <KindChips bind:kind />
  <span class="grow"></span>
  <wa-dropdown placement="bottom-end" onwa-select={make}>
    <wa-button slot="trigger" variant="brand"><wa-icon slot="start" name="plus"></wa-icon> New block</wa-button>
    <wa-dropdown-item value="text"><wa-icon slot="icon" name="align-left"></wa-icon>Instructions</wa-dropdown-item>
    <wa-dropdown-item value="doc"><wa-icon slot="icon" name="book"></wa-icon>Document</wa-dropdown-item>
    <wa-dropdown-item value="folder"><wa-icon slot="icon" name="folder"></wa-icon>Folder of documents from git</wa-dropdown-item>
    <wa-dropdown-item value="skill"><wa-icon slot="icon" name="wand-magic-sparkles"></wa-icon>Skill</wa-dropdown-item>
    <wa-dropdown-item value="skills"><wa-icon slot="icon" name="code-branch"></wa-icon>Skills from git</wa-dropdown-item>
    <wa-dropdown-item value="mcp"><wa-icon slot="icon" name="plug"></wa-icon>MCP server</wa-dropdown-item>
    <wa-dropdown-item value="group"><wa-icon slot="icon" name="layer-group"></wa-icon>Group</wa-dropdown-item>
  </wa-dropdown>
</div>

{#if note}<wa-callout size="s" variant="warning">{note}</wa-callout>{/if}
{#if !signIn.isPending}<ErrorNote error={refused} />{/if}
<ErrorNote error={error ?? (editing || writing ? null : change.error)} />

{#each sections as s (s.id)}
  {@const ts = shown.filter((t) => t.project_id === s.id)}
  <section style="--level: var(--uf-level-{s.id ? 'project' : 'company'})">
    {#if s.title}<h2><i></i>{s.title}</h2>{/if}
    {#each ts as t (t.key)}
      <div class={['block', { inherited: !mine(t), holds: opened.has(t.key) }]}>
        {@render row(t, false)}
        {#if t.source?.error}<div class="more"><ErrorNote error="The last check failed, runs get what was read before: {t.source.error}" /></div>{/if}
        {#if t.server?.error && !needsSignIn(t.server)}<div class="more"><ErrorNote error="The last check failed: {t.server.error}" /></div>{/if}
        {#if opened.has(t.key)}
          <div class="kids">
            {#if t.source}
              {#each inside(t) as i (i.key)}{@render row(i, true)}{:else}<p class="quiet small">Nothing was found in it.</p>{/each}
              {#if t.source.skipped?.length}
                <wa-details appearance="plain" class="small" summary="{t.source.skipped.length} left out">
                  {#each t.source.skipped as line (line)}<div class="quiet">{line}</div>{/each}
                </wa-details>
              {/if}
            {:else}
              {@const ids = t.block.blocks ?? []}
              {#each ids as id, i (id)}
                {@const b = bs.block(id)}
                {@const k = b && thingOf(b)}
                {#if b}
                  <div class="row">
                    <span class="icon"><wa-icon name={k?.icon ?? kindIcon[b.kind]}></wa-icon></span>
                    <button type="button" class="name" onclick={() => (k && !k.source ? open(k) : b.kind === 'text' || b.kind === 'group' ? (editing = b) : undefined)}>
                      <b class="anywhere">{b.name || kindName[b.kind]}</b><span class="sub">{k ? `${what(k)}${k.about ? ` · ${k.about}` : ''}` : `${kindName[b.kind]} · only in this group`}</span>
                    </button>
                    {#if mine(t)}
                      <wa-dropdown placement="bottom-end" onwa-select={(e: CustomEvent<{ item: { value: string } }>) => regroup(e.detail.item.value, t.block.id, id, i)}>
                        <wa-button slot="trigger" size="s" appearance="plain" title="What to do with {b.name}"><wa-icon name="ellipsis" label="What to do with {b.name}"></wa-icon></wa-button>
                        {#if i > 0}<wa-dropdown-item value="up"><wa-icon slot="icon" name="arrow-up"></wa-icon>Move up</wa-dropdown-item>{/if}
                        {#if i < ids.length - 1}<wa-dropdown-item value="down"><wa-icon slot="icon" name="arrow-down"></wa-icon>Move down</wa-dropdown-item>{/if}
                        <wa-dropdown-item value="out" variant="danger"><wa-icon slot="icon" name="trash"></wa-icon>Take out of {t.name}</wa-dropdown-item>
                      </wa-dropdown>
                    {/if}
                  </div>
                {/if}
              {:else}
                <p class="quiet small">Empty.</p>
              {/each}
              {#if mine(t)}
                <div class="fill"><wa-button size="s" onclick={() => (filling = t.block.id)}><wa-icon slot="start" name="plus"></wa-icon> Add to {t.name}</wa-button></div>
              {/if}
            {/if}
          </div>
        {/if}
      </div>
    {:else}
      {#if layout.data && registry.data}
        {#if s.id === project && !search && !kind}
          <Card><Empty icon="layer-group">{project ? 'Nothing of its own yet. A new block here is for this project only.' : 'No blocks yet. Write instructions, or add documents and skills.'}</Empty></Card>
        {:else}
          <p class="quiet small">{search || kind ? 'Nothing like that here.' : 'Nothing here.'}</p>
        {/if}
      {/if}
    {/each}
  </section>
{/each}

{#if editing}
  <BlockDialog block={editing} {bs} {names} editable={editing.project_id === project} where={editing.project_id === project ? undefined : '/company/blocks'}
    busy={change.isPending} error={change.error} onsave={(b) => apply({ blocks: [b] }, () => (editing = null))} onclose={() => (editing = null)} />
{/if}
{#if writing}
  <WriteDialog kind={writing.kind} title={writing.kind === 'group' ? 'New group' : 'New instructions'} library={!!writing.into} {project} busy={change.isPending} error={change.error} onsave={written} onclose={() => (writing = null)} />
{/if}
{#if filling}
  {@const into = filling}
  <AddDialog {bs} container={into} title="Add to {bs.block(into)?.name}" has={(t) => (inGroup(into, t) ? 'in the group' : '')} projectName={here?.name ?? ''}
    onpick={(b) => place(into, b)} onwrite={(kind) => (writing = { kind, into })} onclose={() => (filling = 0)} />
{/if}
{#if item}<ItemDialog id={item.id} kind={item.kind} {project} onclose={() => (item = null)} />{/if}
{#if folder}<FolderDialog source={sourceOf(folder.id)} {project} onclose={() => (folder = null)} />{/if}
{#if addingSkills}<SourceDialog {project} onclose={() => (addingSkills = false)} />{/if}
{#if addingServer}<ServerDialog {project} onadded={added} onclose={() => (addingServer = false)} />{/if}
{#if serverEdited}<ServerDialog server={serverEdited} {project} onclose={() => (editingServer = 0)} />{/if}
{#if updatingSource}<UpdateDialog source={updatingSource} onclose={() => (updating = 0)} />{/if}
{#if choosingServer}<ToolsDialog server={choosingServer} onclose={() => (choosing = 0)} />{/if}

<style>
  .top {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-s);
  }
  .search {
    width: 15rem;
  }
  section {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: var(--uf-space-sm);
  }
  h2 {
    display: flex;
    align-items: center;
    gap: var(--wa-space-xs);
    margin: 0;
    font-size: var(--wa-font-size-m);
  }
  h2 i {
    width: 9px;
    height: 9px;
    background: var(--level);
    border-radius: 3px;
  }
  .block {
    min-width: 0;
    background: var(--uf-block);
    border-radius: var(--uf-radius-card);
    box-shadow: var(--uf-shadow-card);
  }
  .inherited {
    background: var(--uf-block-inherited);
    box-shadow: 0 0 0 1px var(--uf-line);
  }
  .holds {
    background: var(--uf-block-open);
  }
  .row {
    display: flex;
    align-items: center;
    gap: var(--wa-space-xs);
    min-height: var(--uf-block-row);
    padding: var(--wa-space-2xs) var(--wa-space-2xs) var(--wa-space-2xs) var(--uf-space-sm);
  }
  .kids {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: var(--wa-space-xs);
    padding: 0 var(--uf-space-sm) var(--uf-space-sm);
  }
  .kids .row {
    background: var(--uf-block-step);
    border-radius: var(--uf-radius-control);
  }
  .more {
    padding: 0 var(--uf-space-sm) var(--uf-space-sm);
  }
  .icon {
    display: grid;
    place-items: center;
    width: var(--uf-tile);
    height: var(--uf-tile);
    flex: none;
    border-radius: var(--uf-radius-chip);
    background: var(--uf-tray);
    color: var(--level);
    font-size: var(--uf-icon-s);
  }
  .name {
    display: block;
    flex: 1;
    min-width: 0;
    height: auto;
    padding: var(--wa-space-3xs) 0;
    border: 0;
    background: none;
    color: inherit;
    font: inherit;
    text-align: start;
    cursor: pointer;
  }
  .name b {
    display: block;
    font-weight: var(--wa-font-weight-semibold);
  }
  .off b {
    color: var(--wa-color-text-quiet);
    text-decoration: line-through;
  }
  .sub {
    display: block;
    overflow: hidden;
    color: color-mix(in oklab, var(--wa-color-text-quiet), var(--wa-color-text-normal) 35%);
    font-size: var(--wa-font-size-xs);
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .tags {
    display: flex;
    flex-wrap: wrap;
    justify-content: flex-end;
    gap: var(--wa-space-2xs);
  }
  @media (max-width: 700px) {
    .fill {
      text-align: end;
    }
    .search {
      flex: 1;
      width: auto;
      min-width: 0;
    }
    .top > .grow {
      display: none;
    }
    /* The kinds in a line of their own, from edge to edge of the page. */
    .top > :global(.chips) {
      order: 1;
      flex: none;
      width: calc(100% + 2 * var(--uf-page-pad));
      margin-inline: calc(-1 * var(--uf-page-pad));
      padding-inline: var(--uf-page-pad);
    }
    .sub {
      display: -webkit-box;
      -webkit-box-orient: vertical;
      -webkit-line-clamp: 2;
      line-clamp: 2;
      white-space: normal;
    }
    /* What is wrong goes under the name, which would have no room. */
    .row:has(.warn, .tags > wa-button) {
      flex-wrap: wrap;
    }
    .row:has(.warn, .tags > wa-button) .name {
      flex-basis: calc(100% - 90px);
    }
    .row:has(.warn, .tags > wa-button) .tags {
      order: 1;
      flex-basis: 100%;
      justify-content: flex-start;
      padding: 0 0 var(--wa-space-2xs) calc(var(--uf-tile) + var(--wa-space-xs));
    }
  }
</style>
