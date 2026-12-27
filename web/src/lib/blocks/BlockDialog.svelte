<script lang="ts">
  // A block, to change where it may be changed, or to read: what it says
  // or gives, where it is placed and who gets it.
  import { createQuery } from '@tanstack/svelte-query'
  import { untrack } from 'svelte'
  import { checked, value } from '#lib/dom.ts'
  import { usable } from '#lib/mcp.ts'
  import { q } from '#lib/queries.ts'
  import type { Block, Level } from '#lib/types.ts'
  import Dialog from '#lib/ui/Dialog.svelte'
  import { kindName, type Blocks, type Names } from './blocks.ts'
  import TextEditor from './TextEditor.svelte'
  import { lacks, mentions } from './mentions.ts'

  let { block, bs, names, at, editable, busy = false, error = null, onsave, onclose, onreplace, where }: {
    block: Block
    bs: Blocks
    names: Names
    // Who is looked at as getting it.
    at?: Level
    editable: boolean
    busy?: boolean
    error?: Error | null
    onsave: (b: Block) => void
    onclose: () => void
    // Replacing it only at this level, when it may be.
    onreplace?: () => void
    // Where it is changed, when not here.
    where?: string
  } = $props()

  let open = $state(true)
  let b = $state(untrack(() => structuredClone($state.snapshot(block)) as Block))
  const reach = createQuery(() => q.reach(block.id))
  const registry = createQuery(() => q.knowledge())
  const servers = createQuery(() => q.mcp())
  const agents = createQuery(() => q.agents())

  const item = $derived(registry.data?.items?.find((i) => i.id === b.item_id))
  const source = $derived(registry.data?.sources?.find((s) => s.id === b.source_id))
  const server = $derived(servers.data?.servers?.find((s) => s.id === b.server_id))
  const allowed = $derived(server?.tools.filter(usable) ?? [])
  const usedIn = $derived(bs.usedIn(block.id, names))
  const agentName = (r: { persona: string; project_id: number }) =>
    `${names.personas.find((p) => p.name === r.persona)?.display_name ?? r.persona} in ${names.projects.find((x) => x.id === r.project_id)?.name ?? r.project_id}`
  const who = $derived((reach.data ?? []).map(agentName))
  // Of those who get it, who lacks something it names as it is written now.
  const lacking = $derived.by(() => {
    const named = b.kind === 'text' ? mentions(b.text, registry.data, b.project_id) : []
    return (agents.data ?? []).filter((a) => a.blocks.includes(block.id))
      .map((a) => ({ a, missing: named.filter((m) => lacks(a, m)) })).filter((x) => x.missing.length)
  })

  const tool = (name: string) => (e: Event) => {
    const on = checked(e)
    const now = b.tools ?? allowed.map((t) => t.name)
    b.tools = on ? [...new Set([...now, name])] : now.filter((t) => t !== name)
  }
</script>

<Dialog title={block.name || kindName[block.kind]} size={b.kind === 'text' ? 'xl' : 'l'} bind:open {onclose} onsubmit={editable ? () => onsave($state.snapshot(b) as Block) : undefined}
  {busy} {error} disabled={!b.name.trim() && (b.kind === 'text' || b.kind === 'group')} note={editable ? 'New runs get it.' : ''}>
  {#snippet actions()}
    {#if onreplace}<wa-button onclick={onreplace}><wa-icon slot="start" name="clone"></wa-icon> Replace only here</wa-button>{/if}
    {#if where}<wa-button href={where} variant="brand">Change it where it is</wa-button>{/if}
  {/snippet}
  <div class="note small">
    <span>{usedIn.length ? `In ${usedIn.join(', ')}` : 'Not placed anywhere'}.</span>
    <span class="quiet">{who.length ? `Reaches ${who.join(', ')}.` : 'No persona gets it now.'}</span>
  </div>

  {#if b.kind === 'text' || b.kind === 'group'}
    <wa-input label="Name" required readonly={!editable} value={b.name} oninput={(e: Event) => (b.name = value(e))}></wa-input>
  {/if}
  {#if b.kind === 'text'}
    <TextEditor bind:text={b.text} project={b.project_id} {at} readonly={!editable} label="What the agent is told" hint="As it is written; badges are filled in for whoever gets it." />
    {#if lacking.length}
      <ul class="list small">
        {#each lacking as { a, missing } (`${a.persona}/${a.project_id}`)}
          <li><span class="tag warn">misses {missing.length}</span><span class="grow"><a href="/projects/{a.project_id}/team/{encodeURIComponent(a.persona)}">{agentName(a)}</a> does not get {missing.map((m) => `@${m.name}`).join(', ')}</span></li>
        {/each}
      </ul>
    {/if}
  {:else if b.kind === 'group'}
    <wa-checkbox checked={b.heading} disabled={!editable} onchange={(e: Event) => (b.heading = checked(e))}>Put its name above its blocks as a heading</wa-checkbox>
    <ul class="list small">
      {#each b.blocks ?? [] as id (id)}{@const k = bs.block(id)}<li><span class="grow">{k?.name || kindName[k?.kind ?? 'text']}</span><span class="quiet">{kindName[k?.kind ?? 'text']}</span></li>{:else}<li class="quiet">Empty</li>{/each}
    </ul>
  {:else if b.kind === 'skill' || b.kind === 'doc'}
    <p>{item ? item.description || 'No description.' : source ? `All ${b.kind === 'skill' ? 'skills' : 'documents'} of ${b.name}, those added later too.` : 'It is gone.'}</p>
    <p class="quiet small">The agent is told where it is and what it is about, and reads it when it needs it.</p>
    <a class="small" href={(item ?? source)?.project_id ? `/projects/${(item ?? source)?.project_id}/blocks` : '/company/blocks'}>See it in Blocks</a>
  {:else if b.kind === 'mcp'}
    {#if server}
      <wa-checkbox checked={b.tools === null} disabled={!editable} onchange={(e: Event) => (b.tools = checked(e) ? null : allowed.map((t) => t.name))}>
        All the tools allowed, those allowed later too
      </wa-checkbox>
      {#if b.tools !== null}
        <div class="stack tight">
          {#each allowed as t (t.name)}
            <wa-checkbox checked={b.tools.includes(t.name)} disabled={!editable} onchange={tool(t.name)}>{t.name}<span slot="hint">{t.description}</span></wa-checkbox>
          {/each}
        </div>
      {/if}
      {#if !allowed.length}<p class="warn small">None of its tools is allowed yet: choose them in Blocks.</p>{/if}
    {:else}
      <p class="quiet">The server is gone.</p>
    {/if}
  {/if}
  {#if editable && (b.kind === 'text' || b.kind === 'group')}
    <wa-checkbox checked={b.library} onchange={(e: Event) => (b.library = checked(e))}>
      Reusable
      <span slot="hint">It is on the Blocks page, to be placed elsewhere too. One that is not is gone once nothing uses it.</span>
    </wa-checkbox>
  {/if}
</Dialog>

<style>
  .note {
    display: grid;
    gap: var(--wa-space-3xs);
    padding: var(--wa-space-xs) var(--wa-space-s);
    background: var(--uf-sunken);
    border-radius: var(--uf-radius-control);
  }
</style>
