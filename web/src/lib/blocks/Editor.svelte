<script lang="ts">
  // The blocks of one level: the company's (neither persona nor project),
  // a persona's, a project's, or a persona's in a project. Above its own
  // are those it inherits, and beside them the prompt they make (ADR 0028).
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { SvelteSet } from 'svelte/reactivity'
  import { api } from '#lib/api.ts'
  import { keys, q, queryClient } from '#lib/queries.ts'
  import type { Block, BlockChange, BlockNode, Level } from '#lib/types.ts'
  import ErrorNote from '#lib/ui/ErrorNote.svelte'
  import AddDialog from './AddDialog.svelte'
  import BlockDialog from './BlockDialog.svelte'
  import { Blocks, kindName, levelHref, levelKind, levelName, merge, newBlock, sameLevel, type Container, type Names, type Written } from './blocks.ts'
  import type { Act, EditorCtx } from './editor.ts'
  import Prompt from './Prompt.svelte'
  import Row from './Row.svelte'
  import WriteDialog from './WriteDialog.svelte'

  let { persona = '', project = 0 }: { persona?: string; project?: number } = $props()

  const layout = createQuery(() => q.blocks())
  const preview = createQuery(() => q.preview(project, persona))
  const personas = createQuery(() => q.personas())
  const projects = createQuery(() => q.projects())
  const texts = createQuery(() => q.texts())

  const own = $derived<Level>({ persona, project_id: project })
  const names = $derived<Names>({ personas: personas.data ?? [], projects: projects.data ?? [] })
  const bs = $derived(new Blocks(layout.data ?? { blocks: [], lists: [], overrides: [] }, own))
  const full = $derived(!!persona && !!project)
  const levelOf = (l: Level) => levelName(l, names)
  const projectName = $derived(names.projects.find((p) => p.id === project)?.name ?? '')

  const opened = new SvelteSet<number>()
  let hit = $state(0)
  let selection = $state<number[] | null>(null)
  let view = $state<'blocks' | 'prompt'>('blocks')
  let note = $state('')

  // What a dialog is open for.
  let editing = $state<{ node: BlockNode; editable: boolean; canReplace: boolean } | null>(null)
  let adding = $state<Container | null>(null)
  let writing = $state<{ kind: 'text' | 'group'; into?: Container; replace?: BlockNode; group?: number[]; name?: string; text?: string; hint?: string } | null>(null)

  const change = createMutation(() => ({
    mutationFn: (c: BlockChange) => api.changeBlocks(c),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: keys.blocks }),
  }))
  function apply(c: BlockChange | string, then?: () => void) {
    if (typeof c === 'string') {
      note = c
      return
    }
    note = ''
    change.mutate(c, { onSuccess: () => then?.() })
  }

  const offAt = (id: number) => bs.override(id)
  function act(a: Act, node: BlockNode, container: Container, index: number) {
    const id = node.block_id
    const o = offAt(id)
    const keep = { ...own, block_id: id, off: o?.off ?? false, replacement: o?.replacement ?? 0 }
    switch (a) {
      case 'edit':
      case 'show': {
        const placedHere = sameLevel(node.level, own) && container === 'list'
        editing = { node, editable: a === 'edit', canReplace: !placedHere && node.block.kind === 'text' && !o?.replacement }
        return
      }
      case 'off':
        return apply({ overrides: [{ ...keep, off: true }] })
      case 'on':
        return apply({ overrides: [{ ...keep, off: false }] })
      case 'original':
        return apply({ overrides: [{ ...keep, replacement: 0 }] })
      case 'replace':
        writing = { kind: 'text', replace: node, name: node.block.name, text: node.block.text }
        return
      case 'up':
        return apply(bs.move(id, container, container, index - 1))
      case 'down':
        return apply(bs.move(id, container, container, index + 2))
      case 'library':
        return apply({ blocks: [{ ...node.block, library: true }] })
      case 'remove':
        return apply(bs.set(container, bs.items(container).filter((x) => x !== id)))
      case 'apart': {
        const list = bs.items(container)
        const inside = (node.block.blocks ?? []).filter((k) => !list.includes(k))
        const next = [...list]
        next.splice(index, 1, ...inside)
        return apply(bs.set(container, next))
      }
      case 'add-into':
        opened.add(node.block.id)
        adding = node.block.id
        return
    }
  }

  // Adding a block of the library, or a new one of a skill, a document or
  // a server.
  function pick(into: Container, b: Block) {
    if (into !== 'list') opened.add(into)
    apply(bs.add(into, b))
  }
  function written(w: Written) {
    const at = writing
    if (!at) return
    const fields = { name: w.name, text: w.text, heading: w.heading, library: w.library }
    if (at.replace) {
      const b = newBlock('text', project, { name: w.name, text: w.text })
      const o = offAt(at.replace.block_id)
      return apply({ blocks: [b], overrides: [{ ...own, block_id: at.replace.block_id, off: o?.off ?? false, replacement: -1 }] }, () => (writing = null))
    }
    if (at.group) {
      // The picked blocks become a group, where the first of them was.
      const g = newBlock('group', project, { ...fields, blocks: at.group })
      const list = bs.list()
      const first = list.findIndex((x) => at.group!.includes(x))
      const next = list.filter((x) => !at.group!.includes(x))
      next.splice(first, 0, -1)
      return apply(merge({ blocks: [g] }, bs.set('list', next)), () => {
        writing = null
        selection = null
      })
    }
    const b = newBlock(at.kind, project, fields)
    if (at.into !== undefined && at.into !== 'list') opened.add(at.into)
    apply(bs.add(at.into ?? 'list', b), () => (writing = null))
  }

  // Dragging a block by its grip, by mouse, finger or pencil.
  let drag = $state<{ id: number; from: Container; x: number; y: number; moved: boolean; to?: { c: Container; at: number; into: boolean; rect: DOMRect; before: boolean } } | null>(null)
  function grab(e: PointerEvent, id: number, from: Container) {
    if (e.button) return
    e.preventDefault()
    drag = { id, from, x: e.clientX, y: e.clientY, moved: false }
    const move = (m: PointerEvent) => {
      if (!drag) return
      if (!drag.moved && Math.hypot(m.clientX - drag.x, m.clientY - drag.y) < 5) return
      drag.moved = true
      drag.x = m.clientX
      drag.y = m.clientY
      drag.to = aim(m.clientX, m.clientY)
    }
    const up = () => {
      removeEventListener('pointermove', move)
      removeEventListener('pointerup', up)
      removeEventListener('pointercancel', up)
      const d = drag
      drag = null
      if (d?.moved && d.to) {
        if (d.to.into) opened.add(d.to.c as number)
        apply(bs.move(d.id, d.from, d.to.c, d.to.at))
      }
    }
    addEventListener('pointermove', move)
    addEventListener('pointerup', up)
    addEventListener('pointercancel', up)
  }
  function aim(x: number, y: number) {
    const el = document.elementFromPoint(x, y)?.closest<HTMLElement>('[data-drop]')
    if (!el) return undefined
    const rect = el.getBoundingClientRect()
    const f = (y - rect.top) / rect.height
    const group = Number(el.dataset.group)
    if (group && group !== drag?.id && f > 0.28 && f < 0.72) return { c: group, at: bs.items(group).length, into: true, rect, before: false }
    const c: Container = el.dataset.container === 'list' ? 'list' : Number(el.dataset.container)
    const i = Number(el.dataset.index)
    const before = f < 0.5 || el.classList.contains('add') || el.classList.contains('drop')
    return { c, at: before ? i : i + 1, into: false, rect, before }
  }
  function key(e: KeyboardEvent, id: number, from: Container, index: number) {
    if (e.key !== 'ArrowUp' && e.key !== 'ArrowDown') return
    e.preventDefault()
    const at = e.key === 'ArrowUp' ? index - 1 : index + 2
    if (at < 0 || at > bs.items(from).length) return
    const target = e.currentTarget as HTMLElement
    apply(bs.move(id, from, from, at))
    // The grip keeps the focus where the block went.
    setTimeout(() => target.closest('[data-container]')?.parentElement?.querySelector<HTMLElement>('.grip')?.focus(), 300)
  }

  const ctx = $derived<EditorCtx>({
    bs, own, names, levelOf, hit, opened, selection,
    toggle: (id) => (opened.has(id) ? opened.delete(id) : opened.add(id)),
    select: (id) => (selection = selection?.includes(id) ? selection.filter((x) => x !== id) : [...(selection ?? []), id]),
    act, grab, key,
  })
  const levels = $derived(preview.data?.tree.levels ?? [])
  const uniflow = $derived((preview.data?.parts ?? []).filter((p) => !p.block))
  const editingBlock = $derived(editing ? (bs.block(editing.node.block.id) ?? editing.node.block) : null)
  const showHit = (id: number) => (hit = hit === id ? 0 : id)
</script>

<div class="seg">
  <button type="button" class:on={view === 'blocks'} onclick={() => (view = 'blocks')}>Blocks</button>
  <button type="button" class:on={view === 'prompt'} onclick={() => (view = 'prompt')}>Prompt</button>
</div>

<ErrorNote error={preview.error ?? layout.error ?? change.error} />
{#if note}<wa-callout size="s" variant="warning">{note}</wa-callout>{/if}

{#if preview.data && layout.data}
  <div class="cols" data-view={view}>
    <div class="levels">
      {#each levels as l (`${l.persona}/${l.project_id}`)}
        {@const mine = sameLevel(l, own)}
        <section class:inherited={!mine} style="--level: var(--uf-level-{levelKind(l)})">
          <div class="head">
            <i class="dot"></i><h2>{levelOf(l)}</h2>
            {#if !mine}<span class="quiet tiny">inherited</span>{/if}
            <span class="grow"></span>
            {#if mine}
              {#if selection}
                <wa-button size="s" variant="brand" disabled={!selection.length || change.isPending}
                  onclick={() => (writing = { kind: 'group', group: bs.list().filter((x) => selection!.includes(x)) })}>Make a group of {selection.length}</wa-button>
                <wa-button size="s" appearance="plain" onclick={() => (selection = null)}>Cancel</wa-button>
              {:else if l.nodes.length > 1}
                <wa-button size="s" appearance="plain" onclick={() => (selection = [])}>Select</wa-button>
              {/if}
              <wa-button size="s" onclick={() => (adding = 'list')}><wa-icon slot="start" name="plus"></wa-icon> Add</wa-button>
            {:else}
              <a class="small" href={levelHref(l)}>Change there</a>
            {/if}
          </div>
          <div class="list">
            {#each l.nodes as n, i (n.block_id)}
              <Row node={n} container="list" index={i} editable={mine} {ctx} />
            {:else}
              {#if mine}
                <div class="drop" data-drop="" data-container="list" data-index="0">
                  {#if levelKind(l) === 'project'}
                    <span>Tell the agents what this project is, how it is run and what to watch out for.</span>
                    <wa-button size="s" onclick={() => (writing = { kind: 'text', name: `About ${projectName}`, hint: 'What is it? How is it run and checked? What to watch out for?' })}>Write about this project</wa-button>
                  {:else if levelKind(l) === 'here'}
                    Nothing of its own: it works here as it does everywhere.
                  {:else}
                    Nothing here yet.
                  {/if}
                </div>
              {:else}
                <p class="quiet small">Nothing here.</p>
              {/if}
            {/each}
          </div>
        </section>
      {/each}
      {#if full && uniflow.length}
        <section class="inherited" style="--level: var(--uf-level-uniflow)">
          <div class="head"><i class="dot"></i><h2>uniflow</h2><span class="quiet tiny">always there, filled in by each run</span><span class="grow"></span><a class="small" href="/company/texts">Change its texts</a></div>
          <ul class="said">
            {#each uniflow as p, i (i)}<li>{texts.data?.texts.find((t) => t.key === p.said)?.title ?? p.kind}</li>{/each}
          </ul>
        </section>
      {/if}
    </div>
    <Prompt preview={preview.data} {names} {levelOf} {hit} onhit={showHit} {full} />
  </div>
{:else}
  <wa-spinner></wa-spinner>
{/if}

{#if drag?.moved}
  <div class="ghost" style="left: {drag.x + 12}px; top: {drag.y + 8}px">{bs.block(drag.id)?.name || kindName[bs.block(drag.id)?.kind ?? 'text']}</div>
  {#if drag.to}
    {@const r = drag.to.rect}
    {#if drag.to.into}
      <div class="mark into" style="left: {r.left}px; top: {r.top}px; width: {r.width}px; height: {r.height}px"></div>
    {:else}
      <div class="mark" style="left: {r.left}px; top: {(drag.to.before ? r.top : r.bottom) - 2}px; width: {r.width}px"></div>
    {/if}
  {/if}
{/if}

{#if editing && editingBlock}
  {@const where = !editing.editable && !sameLevel(editing.node.level, own) ? levelHref(editing.node.level) : undefined}
  <BlockDialog block={editingBlock} {bs} {names} editable={editing.editable} busy={change.isPending} error={change.error}
    {where} onreplace={editing.canReplace ? () => { const n = editing!.node; editing = null; act('replace', n, 'list', 0) } : undefined}
    onsave={(b) => apply({ blocks: [b] }, () => (editing = null))} onclose={() => (editing = null)} />
{/if}
{#if adding !== null}
  {@const into = adding}
  <AddDialog {bs} container={into} title={into === 'list' ? `Add to ${levelOf(own)}` : `Add to ${bs.block(into)?.name}`}
    onpick={(b) => pick(into, b)} onwrite={(kind) => (writing = { kind, into })} onclose={() => (adding = null)} />
{/if}
{#if writing}
  <WriteDialog kind={writing.kind} name={writing.name} text={writing.text} hint={writing.hint}
    title={writing.replace ? `Replace ${writing.replace.block.name} only here` : writing.group ? `Group ${writing.group.length} blocks` : writing.kind === 'group' ? 'New group' : 'New text'}
    library={!writing.replace} busy={change.isPending} error={change.error} onsave={written} onclose={() => (writing = null)} />
{/if}

<style>
  .cols {
    display: grid;
    grid-template-columns: minmax(0, 1.08fr) minmax(0, 1fr);
    gap: var(--uf-gap);
    align-items: start;
  }
  .levels {
    display: grid;
    gap: var(--wa-space-l);
    min-width: 0;
  }
  section {
    display: grid;
    gap: 7px;
    min-width: 0;
  }
  .head {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-xs);
    min-height: 30px;
  }
  h2 {
    margin: 0;
    font-size: var(--wa-font-size-m);
  }
  .dot {
    width: 9px;
    height: 9px;
    flex: none;
    background: var(--level);
    border-radius: 3px;
  }
  .list {
    display: grid;
    gap: 6px;
    min-width: 0;
  }
  .drop {
    display: grid;
    justify-items: start;
    gap: var(--wa-space-xs);
    padding: var(--wa-space-s);
    color: var(--wa-color-text-quiet);
    font-size: var(--wa-font-size-s);
    border: 1.5px dashed var(--uf-line);
    border-radius: var(--uf-radius-card);
  }
  .said {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .said li {
    padding: 1px 8px;
    color: var(--wa-color-text-quiet);
    font-size: var(--wa-font-size-xs);
    background: var(--uf-tray);
    border-radius: var(--uf-radius-chip);
  }
  .ghost {
    position: fixed;
    z-index: 50;
    max-width: 260px;
    padding: 8px 14px;
    background: var(--uf-card);
    border-radius: var(--uf-radius-control);
    box-shadow: var(--uf-shadow-pop);
    font-weight: var(--wa-font-weight-semibold);
    pointer-events: none;
  }
  .mark {
    position: fixed;
    z-index: 49;
    height: 3px;
    background: var(--wa-color-brand-50);
    border-radius: 3px;
    pointer-events: none;
  }
  .mark.into {
    background: transparent;
    box-shadow: 0 0 0 2px var(--wa-color-brand-50);
    border-radius: var(--uf-radius-card);
  }
  .seg {
    display: none;
  }
  @media (max-width: 900px) {
    .cols {
      grid-template-columns: minmax(0, 1fr);
    }
    .seg {
      display: flex;
      padding: 3px;
      background: var(--uf-tray);
      border-radius: var(--uf-radius-tray);
    }
    .seg button {
      flex: 1;
      min-height: var(--uf-control);
      border: 0;
      border-radius: var(--uf-radius-control);
      background: none;
      color: inherit;
      font: inherit;
      font-weight: var(--wa-font-weight-semibold);
      cursor: pointer;
    }
    .seg .on {
      background: var(--uf-card);
      box-shadow: var(--uf-shadow-tab);
    }
    .cols[data-view='blocks'] > :global(.prompt),
    .cols[data-view='prompt'] > .levels {
      display: none;
    }
  }
</style>
