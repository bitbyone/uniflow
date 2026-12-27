<script lang="ts">
  // The blocks of one level: the company's (neither persona nor project),
  // a persona's, a project's, or a persona's in a project. Above its own
  // are those it inherits, and beside them the prompt they make (ADR 0028).
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { SvelteSet } from 'svelte/reactivity'
  import { api } from '#lib/api.ts'
  import { keys, q, queryClient } from '#lib/queries.ts'
  import type { Block, BlockChange, BlockNode, Level, MissingLink } from '#lib/types.ts'
  import ErrorNote from '#lib/ui/ErrorNote.svelte'
  import Tabs from '#lib/ui/Tabs.svelte'
  import AddDialog from './AddDialog.svelte'
  import BlockDialog from './BlockDialog.svelte'
  import { Blocks, levelHref, levelKind, levelName, merge, newBlock, sameLevel, type Container, type Names, type Written } from './blocks.ts'
  import DragMark from './DragMark.svelte'
  import { Dragging } from './dragging.svelte.ts'
  import type { Act, EditorCtx } from './editor.ts'
  import LevelSection from './LevelSection.svelte'
  import Palette from './Palette.svelte'
  import Prompt from './Prompt.svelte'
  import Row from './Row.svelte'
  import { gives, hadFrom, type Thing } from './things.ts'
  import WriteDialog from './WriteDialog.svelte'

  let { persona = '', project = 0 }: { persona?: string; project?: number } = $props()

  const layout = createQuery(() => q.blocks())
  const preview = createQuery(() => q.preview(project, persona))
  const personas = createQuery(() => q.personas())
  const projects = createQuery(() => q.projects())
  const texts = createQuery(() => q.texts())
  const registry = createQuery(() => q.knowledge())
  const agents = createQuery(() => q.agents())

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

  // Where the level has a thing from already.
  const had = (t: Thing) => hadFrom(preview.data?.tree.levels ?? [], t, own, levelOf)
  // Or a group has it, itself.
  const held = (group: number) => (t: Thing) => ((bs.block(group)?.blocks ?? []).some((id) => { const b = bs.block(id); return !!b && gives(b, t) }) ? 'in the group' : '')

  const projectOf = (l: MissingLink) =>
    (l.source_id ? registry.data?.sources?.find((s) => s.id === l.source_id) : registry.data?.items?.find((i) => i.id === l.item_id))?.project_id ?? 0
  const mayHold = (l: MissingLink, group: number) => [0, bs.block(group)?.project_id].includes(projectOf(l))
  function fix(l: MissingLink, to: Container, whole: boolean) {
    const folder = whole && !!l.folder
    apply(bs.insert(to, newBlock(l.kind, project, { source_id: folder ? l.source_id : 0, item_id: folder ? 0 : l.item_id })))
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

  // Adding a block there is, or a new one that gives a skill, a document or
  // a server.
  function pick(into: Container, b: Block) {
    if (into !== 'list') opened.add(into)
    apply(bs.insert(into, b))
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
    apply(bs.insert(at.into ?? 'list', b), () => (writing = null))
  }

  const dragging = new Dragging(() => bs, apply, (group) => opened.add(group))

  const ctx = $derived<EditorCtx>({
    bs, own, names, levelOf, hit, opened, selection,
    toggle: (id) => (opened.has(id) ? opened.delete(id) : opened.add(id)),
    select: (id) => (selection = selection?.includes(id) ? selection.filter((x) => x !== id) : [...(selection ?? []), id]),
    act, grab: dragging.grab, key: dragging.key, fix, mayHold,
    links: full ? (preview.data?.links ?? []) : [],
    lacking: (id) => (full ? [] : (agents.data ?? []).filter((a) => a.links.some((l) => l.block === id && !l.gone))),
  })
  const levels = $derived(preview.data?.tree.levels ?? [])
  const uniflow = $derived((preview.data?.parts ?? []).filter((p) => !p.block))
  const editingBlock = $derived(editing ? (bs.block(editing.node.block.id) ?? editing.node.block) : null)
  const showHit = (id: number) => (hit = hit === id ? 0 : id)
</script>

<div class="views">
  <Tabs wide tabs={[{ label: 'Blocks', value: 'blocks' }, { label: 'Prompt', value: 'prompt' }]} value={view} onpick={(v) => (view = v as typeof view)} />
</div>

<ErrorNote error={preview.error ?? layout.error ?? change.error} />
{#if note}<wa-callout size="s" variant="warning">{note}</wa-callout>{/if}

{#if full && preview.data?.links.length}
  {@const n = preview.data.links.length}
  <wa-callout size="s" variant="warning">{n === 1 ? 'One link leads' : `${n} links lead`} to what {preview.data.persona.display_name} does not get here. {n === 1 ? 'It is' : 'They are'} marked below.</wa-callout>
{/if}

{#if preview.data && layout.data}
  <div class="cols" data-view={view}>
    <div class="levels">
      {#each levels as l (`${l.persona}/${l.project_id}`)}
        {@const mine = sameLevel(l, own)}
        <LevelSection kind={levelKind(l)} title={levelOf(l)} note={mine ? '' : 'inherited'}>
          {#snippet actions()}
            {#if !mine}
              <a class="small" href={levelHref(l)}>Change there</a>
            {:else}
              {#if selection}
                <wa-button size="s" variant="brand" disabled={!selection.length || change.isPending}
                  onclick={() => (writing = { kind: 'group', group: bs.list().filter((x) => selection!.includes(x)) })}>Make a group of {selection.length}</wa-button>
                <wa-button size="s" appearance="plain" onclick={() => (selection = null)}>Cancel</wa-button>
              {:else if l.nodes.length > 1}
                <wa-button size="s" appearance="plain" onclick={() => (selection = [])}>Select</wa-button>
              {/if}
              <span class="add"><wa-button size="s" onclick={() => (adding = 'list')}><wa-icon slot="start" name="plus"></wa-icon> Add block</wa-button></span>
            {/if}
          {/snippet}
          <div class="list" data-own={mine ? '' : undefined}>
            {#each l.nodes as n, i (n.block_id)}
              <Row node={n} container="list" index={i} editable={mine} {ctx} />
            {:else}
              {#if mine}
                <div class="drop" data-drop="" data-container="list" data-index="0">
                  {#if levelKind(l) === 'project'}
                    <span>Tell the agents what this project is, how it is run and what to watch out for.</span>
                    <wa-button size="s" onclick={() => (writing = { kind: 'text', name: `About ${projectName}`, hint: 'What is it? How is it run and checked? What to watch out for?' })}>Write about this project</wa-button>
                  {:else if levelKind(l) === 'here'}
                    Nothing of its own: it works here as it does everywhere. A block placed here is only for it.
                  {:else}
                    Nothing here yet.
                  {/if}
                </div>
              {:else}
                <p class="quiet small">Nothing here.</p>
              {/if}
            {/each}
          </div>
        </LevelSection>
      {/each}
      {#if full && uniflow.length}
        <LevelSection kind="uniflow" title="uniflow" note="always there, filled in by each run">
          {#snippet actions()}<a class="small" href="/company/texts">Change its texts</a>{/snippet}
          <ul class="said">
            {#each uniflow as p, i (i)}<li>{texts.data?.texts.find((t) => t.key === p.said)?.title ?? p.kind}</li>{/each}
          </ul>
        </LevelSection>
      {/if}
    </div>
    <div class="along">
      <aside class="palette" aria-label="Blocks to add">
        <h2>Add a block</h2>
        <Palette {bs} has={had} {projectName} onpick={(b) => pick('list', b)} onwrite={(kind) => (writing = { kind })} ongrab={dragging.grabNew} />
      </aside>
    </div>
    <Prompt preview={preview.data} {names} {levelOf} {hit} onhit={showHit} {full} />
  </div>
{:else}
  <wa-spinner></wa-spinner>
{/if}

<DragMark {dragging} />

{#if editing && editingBlock}
  {@const where = !editing.editable && !sameLevel(editing.node.level, own) ? levelHref(editing.node.level) : undefined}
  <BlockDialog block={editingBlock} {bs} {names} at={own} editable={editing.editable} busy={change.isPending} error={change.error}
    {where} onreplace={editing.canReplace ? () => { const n = editing!.node; editing = null; act('replace', n, 'list', 0) } : undefined}
    onsave={(b) => apply({ blocks: [b] }, () => (editing = null))} onclose={() => (editing = null)} />
{/if}
{#if adding !== null}
  {@const into = adding}
  <AddDialog {bs} container={into} has={into === 'list' ? had : held(into)} {projectName} title={into === 'list' ? `Add to ${levelOf(own)}` : `Add to ${bs.block(into)?.name}`}
    onpick={(b) => pick(into, b)} onwrite={(kind) => (writing = { kind, into })} onclose={() => (adding = null)} />
{/if}
{#if writing}
  <WriteDialog kind={writing.kind} name={writing.name} text={writing.text} hint={writing.hint}
    title={writing.replace ? `Replace ${writing.replace.block.name} only here` : writing.group ? `Group ${writing.group.length} blocks` : writing.kind === 'group' ? 'New group' : 'New instructions'}
    library={!writing.replace} {project} at={own} busy={change.isPending} error={change.error} onsave={written} onclose={() => (writing = null)} />
{/if}

<style>
  .cols {
    display: grid;
    grid-template-columns: minmax(0, 1.35fr) minmax(0, 1fr);
    gap: var(--uf-gap);
    align-items: start;
  }
  .cols > :global(.prompt) {
    position: static;
    grid-column: 1 / -1;
    max-height: none;
  }
  /* As tall as the lists, for the blocks to stay in sight along them. */
  .along {
    align-self: stretch;
    min-width: 0;
  }
  .palette {
    position: sticky;
    top: var(--uf-sticky-top);
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    grid-template-rows: auto auto auto minmax(0, 1fr) auto;
    gap: var(--wa-space-s);
    min-width: 0;
    max-height: calc(100dvh - 2 * var(--uf-sticky-top));
    padding: var(--wa-space-s) var(--uf-card-pad) var(--uf-card-pad);
    background: var(--uf-card);
    border-radius: var(--uf-radius-card);
    box-shadow: var(--uf-shadow-card);
  }
  .add {
    display: none;
  }
  /* Room for the prompt beside them too. */
  @media (min-width: 1500px) {
    .cols {
      grid-template-columns: minmax(0, 1.2fr) minmax(0, 0.9fr) minmax(0, 1.1fr);
    }
    .cols > :global(.prompt) {
      position: sticky;
      grid-column: auto;
      max-height: calc(100dvh - 2 * var(--uf-sticky-top));
    }
  }
  .levels {
    display: grid;
    gap: var(--wa-space-l);
    min-width: 0;
  }
  .list {
    display: grid;
    gap: var(--wa-space-xs);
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
    gap: var(--wa-space-2xs);
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .said li {
    margin: 0;
    padding: var(--wa-space-3xs) var(--uf-space-sm);
    color: var(--wa-color-text-quiet);
    font-size: var(--wa-font-size-xs);
    background: var(--uf-tray);
    border-radius: var(--uf-radius-chip);
  }
  /* Narrow, there is room for one of the two. */
  .views {
    display: none;
  }
  @media (max-width: 900px) {
    .cols {
      grid-template-columns: minmax(0, 1fr);
    }
    .along {
      display: none;
    }
    .add {
      display: contents;
    }
    .views {
      display: block;
    }
    .cols[data-view='blocks'] > :global(.prompt),
    .cols[data-view='prompt'] > .levels {
      display: none;
    }
  }
</style>
