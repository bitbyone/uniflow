<script lang="ts">
  // A text in which an @ names a skill, a document or a folder: those there
  // are come up as one writes, and what the text names is under it.
  import { createQuery } from '@tanstack/svelte-query'
  import { value } from '#lib/dom.ts'
  import { q } from '#lib/queries.ts'
  import { fuzzy } from './fuzzy.ts'
  import { mentionable, mentions } from './mentions.ts'

  let { text = $bindable(), project, readonly = false, label, hint, rows = 14, placeholder = '', required = false }: {
    text: string
    // Whose text it is: a project's may name its own things too.
    project: number
    readonly?: boolean
    label: string
    hint?: string
    rows?: number
    placeholder?: string
    required?: boolean
  } = $props()

  type Area = { value: string | null; input: HTMLTextAreaElement }
  const icons = { skill: 'wand-magic-sparkles', doc: 'book', folder: 'folder' } as const

  const registry = createQuery(() => q.knowledge())
  const all = $derived(mentionable(registry.data, project))
  const named = $derived(mentions(text, registry.data, project))
  let area = $state<Area>()
  // What is written after an @ up to the caret, null when there is none.
  let typed = $state<string | null>(null)
  let at = $state(0)
  const offers = $derived.by(() => {
    if (typed === null) return []
    const t = typed
    return all.map((m) => ({ m, hit: fuzzy(t, m.name) })).filter((x) => x.hit).sort((a, b) => b.hit!.score - a.hit!.score).slice(0, 8).map((x) => x.m)
  })

  function look() {
    const f = area?.input
    const m = f && f.selectionStart === f.selectionEnd ? f.value.slice(0, f.selectionStart).match(/(?:^|[^\p{L}\p{N}_@/.])@([\p{L}\p{N}_./-]*)$/u) : null
    typed = m ? m[1]! : null
    at = 0
  }
  function put(name: string) {
    const f = area?.input
    if (!f || typed === null) return
    const end = f.selectionStart
    const start = end - typed.length
    text = `${f.value.slice(0, start)}${name}${f.value.slice(end)}`
    typed = null
    // Once the field has the new text.
    setTimeout(() => {
      f.focus()
      f.setSelectionRange(start + name.length, start + name.length)
    })
  }
  function ask() {
    const f = area?.input
    if (!f) return
    f.focus()
    const i = f.selectionStart
    const gap = i > 0 && !/[\s(]/.test(f.value[i - 1]!) ? ' @' : '@'
    text = f.value.slice(0, i) + gap + f.value.slice(i)
    setTimeout(() => {
      f.setSelectionRange(i + gap.length, i + gap.length)
      look()
    })
  }
  function key(e: KeyboardEvent) {
    if (typed === null || !offers.length) return
    if (e.key === 'ArrowDown') at = (at + 1) % offers.length
    else if (e.key === 'ArrowUp') at = (at + offers.length - 1) % offers.length
    else if (e.key === 'Enter' || e.key === 'Tab') put(offers[at]!.name)
    else if (e.key === 'Escape') typed = null
    else return
    e.preventDefault()
    e.stopPropagation()
  }
</script>

<div class="area">
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div onkeydowncapture={key}>
    <wa-textarea class="code" bind:this={area} {label} {hint} {rows} {readonly} {placeholder} {required} value={text}
      oninput={(e: Event) => { text = value(e); look() }} onclick={readonly ? undefined : look} onkeyup={(e: KeyboardEvent) => e.key.startsWith('Arrow') && typed === null && look()}></wa-textarea>
  </div>
  {#if typed !== null && offers.length}
    <div class="offers" role="listbox" aria-label="What to name">
      {#each offers as o, i (o.name)}
        <button type="button" role="option" aria-selected={i === at} class:on={i === at} onpointerdown={(e) => e.preventDefault()} onclick={() => put(o.name)}>
          <wa-icon name={icons[o.kind]}></wa-icon><span class="grow"><b class="anywhere">@{o.name}</b>{#if o.about}<small class="quiet cut">{o.about}</small>{/if}</span>
        </button>
      {/each}
    </div>
  {/if}
  <div class="row tight">
    {#if !readonly && all.length}
      <wa-button size="s" onclick={ask}>@ Name a document or a skill</wa-button>
    {/if}
    {#each named as m (m.name)}
      <span class={['tag', { warn: !m.items.length }]} title={m.items.length ? 'The agent is told where it is' : 'Its folder has no such file'}>
        <wa-icon name={m.items.length ? icons[m.kind] : 'triangle-exclamation'}></wa-icon> {m.name}{m.items.length ? '' : ' is not there'}
      </span>
    {/each}
  </div>
</div>

<style>
  .area {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: var(--wa-space-xs);
  }
  .offers {
    display: grid;
    max-height: 15rem;
    overflow-y: auto;
    padding: var(--wa-space-2xs);
    background: var(--uf-card);
    border-radius: var(--uf-radius-control);
    box-shadow: var(--uf-shadow-pop);
  }
  .offers button {
    display: flex;
    align-items: center;
    gap: var(--wa-space-s);
    width: 100%;
    height: auto;
    min-height: 38px;
    padding: var(--wa-space-2xs) var(--uf-space-sm);
    border: 0;
    border-radius: var(--uf-radius-chip);
    background: none;
    color: inherit;
    font: inherit;
    text-align: start;
    cursor: pointer;
  }
  .offers .on,
  .offers button:hover {
    background: var(--uf-hover);
  }
  .offers wa-icon {
    color: var(--wa-color-text-quiet);
    font-size: var(--uf-icon-s);
  }
  .grow {
    display: grid;
    min-width: 0;
  }
  b {
    font: var(--wa-font-weight-semibold) var(--wa-font-size-s) var(--wa-font-family-code);
  }
  .tag wa-icon {
    font-size: var(--uf-icon-s);
  }
</style>
