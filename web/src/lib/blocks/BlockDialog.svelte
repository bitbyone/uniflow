<script lang="ts">
  // A block, to change where it may be changed, or to read: what it says
  // or gives, where it is placed and who gets it.
  import { createQuery } from '@tanstack/svelte-query'
  import { untrack } from 'svelte'
  import { checked, value } from '#lib/dom.ts'
  import { usable } from '#lib/mcp.ts'
  import { q } from '#lib/queries.ts'
  import type { Block } from '#lib/types.ts'
  import Dialog from '#lib/ui/Dialog.svelte'
  import { kindName, type Blocks, type Names } from './blocks.ts'

  let { block, bs, names, editable, busy = false, error = null, onsave, onclose, onreplace, where }: {
    block: Block
    bs: Blocks
    names: Names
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

  const item = $derived(registry.data?.items?.find((i) => i.id === b.item_id))
  const source = $derived(registry.data?.sources?.find((s) => s.id === b.source_id))
  const server = $derived(servers.data?.servers?.find((s) => s.id === b.server_id))
  const allowed = $derived(server?.tools.filter(usable) ?? [])
  const usedIn = $derived(bs.usedIn(block.id, names))
  const who = $derived((reach.data ?? []).map((r) => {
    const p = names.personas.find((p) => p.name === r.persona)
    return `${p?.display_name ?? r.persona} in ${names.projects.find((x) => x.id === r.project_id)?.name ?? r.project_id}`
  }))

  const tool = (name: string) => (e: Event) => {
    const on = checked(e)
    const now = b.tools ?? allowed.map((t) => t.name)
    b.tools = on ? [...new Set([...now, name])] : now.filter((t) => t !== name)
  }
</script>

<Dialog title={block.name || kindName[block.kind]} size="l" bind:open {onclose} onsubmit={editable ? () => onsave($state.snapshot(b) as Block) : undefined}
  {busy} {error} disabled={!b.name.trim() && (b.kind === 'text' || b.kind === 'group')} note={editable ? 'New runs get it.' : ''}>
  {#snippet actions()}
    {#if onreplace}<wa-button onclick={onreplace}><wa-icon slot="start" name="clone"></wa-icon> Replace only here</wa-button>{/if}
    {#if where}<wa-button href={where} variant="brand">Change it where it is</wa-button>{/if}
  {/snippet}
  <div class="note small">
    <span>{usedIn.length ? `In ${usedIn.join(', ')}` : 'Not placed anywhere'}{b.library ? ', and in the library' : ''}.</span>
    <span class="quiet">{who.length ? `Reaches ${who.join(', ')}.` : 'No persona gets it now.'}</span>
  </div>

  {#if b.kind === 'text' || b.kind === 'group'}
    <wa-input label="Name" required readonly={!editable} value={b.name} oninput={(e: Event) => (b.name = value(e))}></wa-input>
  {/if}
  {#if b.kind === 'text'}
    <wa-textarea class="code" label="What the agent is told" hint="Plain text, as it is written." rows="14" readonly={!editable}
      value={b.text} oninput={(e: Event) => (b.text = value(e))}></wa-textarea>
  {:else if b.kind === 'group'}
    <wa-checkbox checked={b.heading} disabled={!editable} onchange={(e: Event) => (b.heading = checked(e))}>Put its name above its blocks as a heading</wa-checkbox>
    <ul class="list small">
      {#each b.blocks ?? [] as id (id)}{@const k = bs.block(id)}<li><span class="grow">{k?.name || kindName[k?.kind ?? 'text']}</span><span class="quiet">{kindName[k?.kind ?? 'text']}</span></li>{:else}<li class="quiet">Empty</li>{/each}
    </ul>
  {:else if b.kind === 'skill' || b.kind === 'doc'}
    <p>{item ? item.description || 'No description.' : source ? `All ${b.kind === 'skill' ? 'skills' : 'documents'} of ${b.name}, those added later too.` : 'It is gone.'}</p>
    {#if b.kind === 'doc'}
      <wa-checkbox checked={b.always} disabled={!editable} onchange={(e: Event) => (b.always = checked(e))}>
        Whole in the prompt, where the block is
        <span slot="hint">Otherwise the agent is told where it is, and reads it when it needs it.</span>
      </wa-checkbox>
    {/if}
    <a class="small" href={b.project_id ? `/projects/${b.project_id}/knowledge` : '/knowledge'}>See it under Knowledge</a>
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
      {#if !allowed.length}<p class="warn small">None of its tools is allowed yet: choose them under Knowledge, MCP servers.</p>{/if}
    {:else}
      <p class="quiet">The server is gone.</p>
    {/if}
  {/if}
  {#if editable}
    <wa-checkbox checked={b.library} onchange={(e: Event) => (b.library = checked(e))}>
      Keep it in the library
      <span slot="hint">To place it elsewhere too; one that is not is gone once nothing uses it.</span>
    </wa-checkbox>
  {/if}
</Dialog>

<style>
  .note {
    display: grid;
    gap: 2px;
    padding: var(--wa-space-xs) var(--wa-space-s);
    background: var(--uf-sunken);
    border-radius: var(--uf-radius-control);
  }
</style>
