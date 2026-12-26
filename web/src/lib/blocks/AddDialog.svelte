<script lang="ts">
  // What may be added to a list or a group: a new text or group, a block
  // of the library, or a skill, a document or an MCP server there is.
  import { createQuery } from '@tanstack/svelte-query'
  import { value } from '#lib/dom.ts'
  import { sourceName } from '#lib/knowledge.ts'
  import { q } from '#lib/queries.ts'
  import type { Block } from '#lib/types.ts'
  import Dialog from '#lib/ui/Dialog.svelte'
  import { kindIcon, kindName, newBlock, type Blocks, type Container } from './blocks.ts'

  let { bs, container, title, onpick, onwrite, onclose }: {
    bs: Blocks
    container: Container
    title: string
    // A block of the library, or a new one of a skill, a document or a
    // server, its id below 0.
    onpick: (b: Block) => void
    onwrite: (kind: 'text' | 'group') => void
    onclose: () => void
  } = $props()

  let open = $state(true)
  let search = $state('')
  const registry = createQuery(() => q.knowledge())
  const servers = createQuery(() => q.mcp())
  const scope = $derived(bs.own.project_id)
  const seen = (p: number) => p === 0 || p === scope
  const here = $derived(bs.items(container))

  interface Pick {
    key: string
    icon: string
    name: string
    about: string
    taken: boolean
    block: Block
  }
  const picks = $derived.by((): Pick[] => {
    const lib = bs.all.filter((b) => b.library && bs.fits(b) && !(container !== 'list' && (b.id === container || bs.holds(b.id, container))))
    // What a block of the level or its groups gives already.
    const gives = (f: (b: Block) => boolean) => here.some((id) => { const b = bs.block(id); return !!b && f(b) })
    return [
      ...lib.map((b) => ({ key: `b${b.id}`, icon: kindIcon[b.kind], name: b.name || kindName[b.kind], taken: here.includes(b.id), block: b,
        about: `${kindName[b.kind]} · ${b.kind === 'group' ? (b.blocks ?? []).map((k) => bs.block(k)?.name).join(', ') : b.text.slice(0, 120)}` })),
      ...(registry.data?.sources ?? []).filter((s) => seen(s.project_id)).map((s) => ({
        key: `s${s.id}`, icon: kindIcon[s.kind], name: `All of ${sourceName(s)}`, about: `${kindName[s.kind]}s of a repository, those added later too`,
        taken: gives((b) => b.source_id === s.id), block: newBlock(s.kind, scope, { source_id: s.id }),
      })),
      ...(registry.data?.items ?? []).filter((i) => seen(i.project_id)).map((i) => ({
        key: `i${i.id}`, icon: kindIcon[i.kind], name: i.name, about: `${kindName[i.kind]} · ${i.description}`,
        taken: gives((b) => b.item_id === i.id), block: newBlock(i.kind, scope, { item_id: i.id }),
      })),
      ...(servers.data?.servers ?? []).filter((s) => seen(s.project_id)).map((s) => ({
        key: `m${s.id}`, icon: kindIcon.mcp, name: s.name, about: `MCP server · ${s.url}`,
        taken: gives((b) => b.server_id === s.id), block: newBlock('mcp', scope, { server_id: s.id }),
      })),
    ]
  })
  const shown = $derived(picks.filter((p) => `${p.name} ${p.about}`.toLowerCase().includes(search.trim().toLowerCase())))

  function pick(p: Pick) {
    open = false
    onpick(p.block)
  }
  function write(kind: 'text' | 'group') {
    open = false
    onwrite(kind)
  }
</script>

<Dialog {title} size="m" bind:open {onclose}>
  <div class="row tight">
    <wa-button onclick={() => write('text')}><wa-icon slot="start" name="align-left"></wa-icon> New text</wa-button>
    <wa-button onclick={() => write('group')}><wa-icon slot="start" name="layer-group"></wa-icon> New group</wa-button>
  </div>
  <wa-input label="From the library, the skills, documents and MCP servers" placeholder="Search" with-clear value={search} oninput={(e: Event) => (search = value(e))}>
    <wa-icon slot="start" name="magnifying-glass"></wa-icon>
  </wa-input>
  <div class="picks">
    {#each shown as p (p.key)}
      <button type="button" class="pick" disabled={p.taken} onclick={() => pick(p)}>
        <span class="icon"><wa-icon name={p.icon}></wa-icon></span>
        <span class="grow"><b class="anywhere">{p.name}</b><small class="quiet cut">{p.taken ? 'Here already' : p.about}</small></span>
      </button>
    {:else}
      <p class="quiet small">{search ? 'Nothing matches.' : 'Nothing yet: write a text, or add skills, documents and MCP servers under Knowledge.'}</p>
    {/each}
  </div>
</Dialog>

<style>
  .picks {
    display: grid;
    gap: 2px;
    max-height: 46vh;
    overflow-y: auto;
  }
  .pick {
    display: flex;
    align-items: center;
    gap: var(--wa-space-s);
    width: 100%;
    height: auto;
    min-height: 44px;
    padding: 6px 8px;
    border: 0;
    border-radius: var(--uf-radius-control);
    background: none;
    color: inherit;
    font: inherit;
    text-align: start;
    cursor: pointer;
  }
  .pick:hover:not(:disabled) {
    background: var(--uf-hover);
  }
  .pick:disabled {
    opacity: 0.5;
    cursor: default;
  }
  .pick .grow {
    display: grid;
    min-width: 0;
  }
  .icon {
    display: grid;
    place-items: center;
    width: 26px;
    height: 26px;
    flex: none;
    border-radius: var(--uf-radius-chip);
    background: var(--uf-tray);
    color: var(--wa-color-text-quiet);
    font-size: var(--uf-icon-s);
  }
</style>
