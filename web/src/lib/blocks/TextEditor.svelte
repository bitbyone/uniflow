<script lang="ts">
  // The words an agent is told. A placeholder in them is a badge, filled in
  // at a run; an @ names a skill, a document or a folder. Both are dragged
  // in from beside it, put in by a click, or written. On a phone, writing
  // takes the whole screen.
  import { createQuery } from '@tanstack/svelte-query'
  import { tick, untrack } from 'svelte'
  import type { EditorView } from '@codemirror/view'
  import { checked } from '#lib/dom.ts'
  import { prefs, setValues } from '#lib/prefs.svelte.ts'
  import { q } from '#lib/queries.ts'
  import type { Level } from '#lib/types.ts'
  import { editor, insert, keepCaret, know, offer } from './codemirror.ts'
  import { mentionable, mentionsAt } from './mentions.ts'
  import Values from './Values.svelte'
  import { values } from './values.ts'

  let { text = $bindable(), project, at, fills = true, readonly = false, label, hint, placeholder = '' }: {
    text: string
    // Whose text it is: a project's may name its own things too.
    project: number
    // Who is looked at as getting it, whose values are shown.
    at?: Level
    // Whether it may have placeholders: a document is a file, the same for
    // everyone.
    fills?: boolean
    readonly?: boolean
    label: string
    hint?: string
    placeholder?: string
  } = $props()

  const registry = createQuery(() => q.knowledge())
  const known = createQuery(() => q.placeholders(at?.project_id || project, at?.persona ?? ''))
  const placeholders = $derived(fills ? known.data : [])
  const personas = createQuery(() => q.personas())
  const named = $derived(mentionable(registry.data, project))
  const all = $derived(values(placeholders ?? [], personas.data ?? [], registry.data, project))
  let view = $state.raw<EditorView>()
  let width = $state(0)
  let height = $state(0)
  let field = $state<HTMLElement>()
  let full = $state(false)

  function start(parent: HTMLElement) {
    return untrack(() => {
      const v = editor(parent, { text, readonly, label, hint: placeholder, onchange: (t) => (text = t) })
      view = v
      return () => v.destroy()
    })
  }
  $effect(() => {
    if (!placeholders || !registry.data) return
    const r = registry.data
    view?.dispatch({ effects: know.of({ fills, values: prefs.values, placeholders, mentionable: named, mentions: (t) => mentionsAt(t, r, project) }) })
  })
  // A keyboard that comes up leaves it less room.
  $effect(() => {
    if (height && view?.hasFocus) keepCaret(view)
  })
  // Going back leaves the whole screen, not the dialog.
  $effect(() => {
    if (!full) return
    const around = field?.closest('wa-dialog')
    const back = (e: Event) => {
      if (e.target !== around) return
      e.preventDefault()
      done()
    }
    around?.addEventListener('wa-hide', back)
    return () => around?.removeEventListener('wa-hide', back)
  })

  // Once the finger is up, wherever the page has scrolled to by then. A
  // badge has taps of its own.
  function write(e: MouseEvent) {
    if (readonly || (e.target as Element).closest('.uf-placeholder') || !matchMedia('(max-width: 700px)').matches) return
    addEventListener('mouseup', () => (full = true), { once: true })
  }
  async function done() {
    view?.contentDOM.blur()
    full = false
    await tick()
    field?.scrollIntoView({ block: 'nearest' })
  }
  // Changed from outside.
  $effect(() => {
    if (view && text !== view.state.doc.toString()) view.dispatch({ changes: { from: 0, to: view.state.doc.length, insert: text } })
  })
</script>

<div class={['area', { alone: readonly }]}>
  <div class={['field', { full }]} data-field data-full={full || undefined} bind:this={field}>
    <div class="row tight">
      <span class="label grow cut">{label}</span>
      {#if fills}<wa-switch size="s" checked={prefs.values} title="Shift and a click, or two, switch one badge" onchange={(e: Event) => setValues(checked(e))}>Show values</wa-switch>{/if}
      {#if full}
        {#if fills}<wa-button size="s" title="Put in a placeholder" onclick={() => view && offer(view)}>{'{{ }}'}</wa-button>{/if}
        <wa-button size="s" variant="brand" onclick={done}>Done</wa-button>
      {/if}
    </div>
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div class="editor" onmousedown={write} bind:clientWidth={width} bind:clientHeight={height} style:--width="{width}px" {@attach start}></div>
    {#if hint}<span class="quiet hint">{hint}</span>{/if}
  </div>
  {#if !readonly}
    <Values {all} onpick={(t) => view && insert(view, t)} />
  {/if}
</div>

<style>
  .area {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 17rem;
    gap: var(--uf-gap);
  }
  .area.alone {
    grid-template-columns: minmax(0, 1fr);
  }
  .field {
    display: grid;
    grid-template-rows: auto 1fr auto;
    gap: var(--wa-space-2xs);
    min-width: 0;
  }
  .label {
    font-size: var(--wa-font-size-s);
    font-weight: var(--wa-form-control-label-font-weight);
  }
  .hint {
    font-size: var(--wa-font-size-xs);
  }
  .editor {
    display: grid;
    grid-template-rows: minmax(0, 1fr);
    min-width: 0;
    height: 21rem;
    background: var(--wa-form-control-background-color);
    border: var(--wa-form-control-border-width) var(--wa-form-control-border-style) var(--wa-form-control-border-color);
    border-radius: var(--uf-radius-control);
    box-shadow: var(--uf-shadow-control);
  }
  .editor:focus-within {
    outline: var(--wa-focus-ring);
    outline-offset: var(--wa-focus-ring-offset);
  }
  .editor :global {
    .cm-editor {
      border-radius: inherit;
      height: 100%;
      min-width: 0;
      outline: none;
      color: inherit;
    }
    .cm-scroller {
      border-radius: inherit;
      font: var(--wa-font-size-xs) / 1.75 var(--wa-font-family-code);
    }
    .cm-content {
      padding: var(--wa-space-xs) 0;
      caret-color: currentColor;
    }
    .cm-line {
      padding-inline: var(--wa-space-s);
    }
    .cm-cursor,
    .cm-dropCursor {
      border-color: currentColor;
    }
    .cm-dropCursor {
      border-inline-start-width: 2px;
    }
    .cm-editor .cm-selectionLayer .cm-selectionBackground {
      background: var(--uf-active-fill);
    }
    .cm-placeholder {
      color: var(--wa-color-text-quiet);
    }
    .uf-placeholder {
      padding: var(--wa-space-3xs) var(--wa-space-xs);
      border-radius: var(--uf-radius-chip);
      background: var(--uf-active-fill);
      color: var(--uf-active-text);
      font-weight: var(--wa-font-weight-semibold);
      cursor: grab;
      overflow-wrap: anywhere;
      /* Two taps are its own, not a zoom. */
      touch-action: manipulation;
    }
    .uf-placeholder.value {
      background: var(--uf-done-fill);
      color: var(--uf-done-text);
    }
    .uf-mention {
      color: var(--uf-active-text);
      font-weight: var(--wa-font-weight-semibold);
    }
    .uf-placeholder.bad,
    .uf-mention.bad {
      background: var(--uf-failed-fill);
      color: var(--uf-failed-text);
    }
    .cm-tooltip.cm-tooltip-autocomplete {
      padding: var(--wa-space-2xs);
      border: 1px solid var(--uf-code-line);
      border-radius: var(--uf-radius-control);
      background: var(--uf-code);
      color: var(--uf-code-key);
      color-scheme: dark;
      box-shadow: var(--uf-shadow-pop);
    }
    .cm-tooltip-autocomplete > ul {
      /* The frame around it is its padding and border. */
      max-width: min(26rem, calc(var(--width) - 2 * var(--wa-space-2xs) - 2px));
      margin: 0;
      padding: 0;
      font-family: var(--wa-font-family-code);
      scrollbar-width: thin;
    }
    .cm-tooltip-autocomplete > ul > li {
      display: flex;
      margin: 0;
      gap: var(--wa-space-s);
      padding: var(--wa-space-xs) var(--uf-space-sm);
      border-radius: var(--uf-radius-chip);
      font-size: var(--wa-font-size-xs);
    }
    .cm-tooltip-autocomplete > ul > li[aria-selected] {
      background: var(--uf-code-on);
      color: inherit;
    }
    .cm-completionDetail {
      flex: 1;
      min-width: 0;
      margin: 0;
      overflow: hidden;
      color: var(--uf-code-value);
      font-style: normal;
      text-align: end;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
  }
  @media (max-width: 700px) {
    .area {
      grid-template-columns: minmax(0, 1fr);
    }
    .editor {
      height: 15rem;
    }
  }
  .field.full {
    position: fixed;
    inset: var(--uf-seen-top, 0) 0 auto;
    z-index: 1;
    height: var(--uf-seen, 100dvh);
    grid-template-rows: auto minmax(0, 1fr);
    padding: calc(var(--wa-space-xs) + env(safe-area-inset-top)) 0 0;
    background: var(--uf-card);
    /* Under the keyboard too, as it comes and goes. */
    box-shadow: 0 100vh 0 var(--uf-card);

    > .row {
      flex-wrap: nowrap;
      padding-inline: var(--wa-space-s);
    }
    .editor {
      height: auto;
      border: 0;
      border-block-start: 1px solid var(--uf-line);
      border-radius: 0;
      box-shadow: none;
      outline: none;
    }
    .hint {
      display: none;
    }
  }
  /* iOS zooms into smaller letters. */
  @supports (-webkit-touch-callout: none) {
    .editor :global(.cm-scroller) {
      font-size: 1rem;
    }
  }
</style>
