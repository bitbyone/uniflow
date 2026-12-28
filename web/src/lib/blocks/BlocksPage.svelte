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
  import ThingDialog, { type Shown } from '#lib/knowledge/ThingDialog.svelte'
  import { keys, q, queryClient } from '#lib/queries.ts'
  import type { Block, BlockChange, BlockKind } from '#lib/types.ts'
  import Card from '#lib/ui/Card.svelte'
  import { confirmed } from '#lib/ui/confirm.svelte.ts'
  import Empty from '#lib/ui/Empty.svelte'
  import ErrorNote from '#lib/ui/ErrorNote.svelte'
  import AddDialog from './AddDialog.svelte'
  import BlockDialog from './BlockDialog.svelte'
  import { Blocks, newBlock, type Written } from './blocks.ts'
  import KindChips from './KindChips.svelte'
  import NewBlock, { type NewKind } from './NewBlock.svelte'
  import { found, gives, things, type Thing } from './things.ts'
  import ThingCard from './ThingCard.svelte'
  import type { PageCtx } from './ThingRow.svelte'
  import { Uses, type Do } from './uses.ts'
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
  const uses = $derived(new Uses(bs, names, registry.data, agents.data ?? [], project))
  const here = $derived(names.projects.find((p) => p.id === project))

  // The sign-in to an MCP server comes back with the server to go on with,
  // or what went wrong.
  const back = page.url.searchParams
  const refused = back.get('error') ?? ''
  const signedIn = Number(back.get('server')) || 0
  let search = $state('')
  let kind = $state<BlockKind | ''>(back.get('kind') === 'mcp' ? 'mcp' : '')
  if (back.has('kind')) void goto(page.url.pathname, { replaceState: true })

  const all = $derived(things(bs, registry.data, servers.data?.servers))
  const matching = $derived(found(all, search, kind).map((f) => f.thing))
  const sections = $derived(project
    ? [{ id: project, title: `Of ${here?.room ? 'this room' : 'this project'}` }, { id: 0, title: 'From the company' }]
    : [{ id: 0, title: '' }])

  const act = createMutation(() => ({ mutationFn: (f: () => Promise<unknown>) => f() }))
  const signIn = createMutation(() => ({ mutationFn: (id: number) => api.signInToMCP(id), onSuccess: ({ url }) => location.assign(url) }))
  const change = createMutation(() => ({
    mutationFn: (c: BlockChange) => api.changeBlocks(c),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: keys.blocks }),
  }))
  // What cannot be changed so, in words.
  let note = $state('')
  function apply(c: BlockChange | string, then?: () => void) {
    note = typeof c === 'string' ? c : ''
    if (typeof c !== 'string') change.mutate(c, { onSuccess: () => then?.() })
  }
  const error = $derived(act.error ?? signIn.error ?? registry.error ?? servers.error ?? layout.error)

  // What a dialog is open for.
  let shown = $state.raw<Shown | null>(signedIn ? { is: 'tools', id: signedIn } : null)
  let editing = $state<Block | null>(null)
  let writing = $state<{ kind: 'text' | 'group'; into?: number } | null>(null)
  // The group something is added to.
  let filling = $state(0)

  const opened = new SvelteSet<string>()
  const toggle = (key: string) => (opened.has(key) ? opened.delete(key) : opened.add(key))
  function open(t: Thing) {
    if (t.server) shown = { is: uses.mine(t) ? 'server' : 'tools', id: t.server.id }
    else if (t.item) shown = { is: 'item', id: t.item.id, kind: t.item.kind }
    else if (!t.source) editing = t.block
    else if (t.kind === 'doc' && uses.mine(t)) shown = { is: 'folder', id: t.source.id }
    else toggle(t.key)
  }
  async function run(a: Do, t: Thing) {
    switch (a) {
      case 'open':
        return open(t)
      case 'tools':
        shown = { is: 'tools', id: t.server!.id }
        return
      case 'check':
        return act.mutate(() => (t.server ? api.checkMCP(t.server.id) : api.checkSource(t.source!.id)))
      case 'off':
      case 'on':
        return apply({ overrides: uses.brings(t).map((id) => ({ ...own, block_id: id, off: a === 'off', replacement: bs.override(id)?.replacement ?? 0 })) })
      case 'company':
        if (t.block.id < 0) return act.mutate(() => (t.server ? api.shareMCP(t.server.id) : t.source ? api.shareSource(t.source.id) : api.shareItem(t.item!.id)))
        if (await confirmed({ title: `Make ${t.name} the company's?`, lines: ['Every project can use it then, with all it holds and names.'], label: 'Make it the company\'s' })) act.mutate(() => api.shareBlock(t.block.id))
        return
      case 'remove':
        if (!(await confirmed({ title: `Remove ${t.name}?`, lines: uses.losses(t), label: 'Remove', danger: true }))) return
        if (t.block.id > 0) return apply({ delete: [t.block.id] })
        return act.mutate(() => (t.server ? api.removeMCP(t.server.id) : t.source ? api.removeSource(t.source.id) : api.removeItem(t.item!.id)))
    }
  }
  const ctx = $derived<PageCtx>({
    uses, all, opened, toggle, open, run, signing: signIn.isPending,
    review: (t) => (shown = { is: 'update', id: t.source!.id }),
    signIn: (t) => signIn.mutate(t.server!.id),
  })

  function make(k: NewKind) {
    if (k === 'text' || k === 'group') writing = { kind: k }
    else if (k === 'doc' || k === 'skill') shown = { is: 'item', id: 0, kind: k }
    else if (k === 'skills') shown = { is: 'skills' }
    else shown = { is: k === 'mcp' ? 'server' : 'folder', id: 0 }
  }
  function written(w: Written) {
    if (!writing) return
    const into = writing.into
    const b = newBlock(writing.kind, project, { ...w, library: into ? w.library : true })
    apply(into ? bs.insert(into, b) : { blocks: [b] }, () => (writing = null))
  }
  // What a group holds, changed in place.
  const held = (group: number) => (t: Thing) => ((bs.block(group)?.blocks ?? []).some((k) => { const b = bs.block(k); return !!b && gives(b, t) }) ? 'in the group' : '')
  function regroup(group: number, a: 'up' | 'down' | 'out', id: number, i: number) {
    if (a === 'out') return apply(bs.set(group, bs.items(group).filter((k) => k !== id)))
    apply(bs.move(id, group, group, a === 'up' ? i - 1 : i + 2))
  }
</script>

<div class="top">
  <wa-input data-live class="search" placeholder="Search blocks" aria-label="Search blocks" with-clear value={search} oninput={(e: Event) => (search = value(e))}>
    <wa-icon slot="start" name="magnifying-glass"></wa-icon>
  </wa-input>
  <KindChips bind:kind />
  <span class="grow"></span>
  <NewBlock onpick={make} />
</div>

{#if note}<wa-callout size="s" variant="warning">{note}</wa-callout>{/if}
{#if !signIn.isPending}<ErrorNote error={refused} />{/if}
<ErrorNote error={error ?? (editing || writing ? null : change.error)} />

{#each sections as s (s.id)}
  <section style="--level: var(--uf-level-{s.id ? 'project' : 'company'})">
    {#if s.title}<h2><i></i>{s.title}</h2>{/if}
    {#each matching.filter((t) => t.project_id === s.id) as t (t.key)}
      <ThingCard {t} {ctx} onedit={(b) => (editing = b)} onfill={() => (filling = t.block.id)} onmove={(a, id, i) => regroup(t.block.id, a, id, i)} />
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
  <AddDialog {bs} container={into} title="Add to {bs.block(into)?.name}" has={held(into)} projectName={here?.name ?? ''}
    onpick={(b) => apply(bs.insert(into, b))} onwrite={(kind) => (writing = { kind, into })} onclose={() => (filling = 0)} />
{/if}
<ThingDialog bind:shown {project} />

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
  @media (max-width: 700px) {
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
  }
</style>
