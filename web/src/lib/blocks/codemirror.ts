// The editor of a text: plain text, in which a placeholder is drawn as a
// badge and a mention is marked. What it holds is what is kept.
import { acceptCompletion, autocompletion, closeCompletion, completionKeymap, type Completion, type CompletionContext } from '@codemirror/autocomplete'
import { defaultKeymap, history, historyKeymap } from '@codemirror/commands'
import { EditorState, Prec, StateEffect, StateField, type Range } from '@codemirror/state'
import { Decoration, drawSelection, dropCursor, EditorView, keymap, placeholder as empty, WidgetType, type DecorationSet } from '@codemirror/view'
import { fuzzy } from './fuzzy.ts'
import { meaning, placed, written } from './placeholders.ts'
import type { Mention } from './mentions.ts'
import type { Placeholder } from '#lib/types.ts'

// Known is what a text may name; it comes and changes after the editor.
export interface Known {
  // Whether the text's placeholders are filled in.
  fills: boolean
  placeholders: Placeholder[]
  mentionable: { name: string; about: string }[]
  mentions: (text: string) => { from: number; to: number; mention: Mention }[]
}

const nothing: Known = { fills: true, placeholders: [], mentionable: [], mentions: () => [] }
export const know = StateEffect.define<Known>()

const known = StateField.define<Known>({
  create: () => nothing,
  update: (v, tr) => tr.effects.reduce((v, e) => (e.is(know) ? e.value : v), v),
})

class Badge extends WidgetType {
  constructor(readonly shown: string, readonly says: string, readonly bad: boolean, readonly moves: boolean) {
    super()
  }
  override eq(o: Badge) {
    return o.shown === this.shown && o.says === this.says && o.bad === this.bad && o.moves === this.moves
  }
  toDOM() {
    const el = document.createElement('span')
    el.className = this.bad ? 'uf-placeholder bad' : 'uf-placeholder'
    el.textContent = this.shown
    el.title = this.says
    el.draggable = this.moves
    return el
  }
  // The browser has to see it pressed, to drag it.
  override ignoreEvent(e: Event) {
    return e.type === 'mousedown'
  }
}

function draw(state: EditorState): DecorationSet {
  const text = state.doc.toString()
  const k = state.field(known)
  const out: Range<Decoration>[] = []
  for (const p of k.fills ? placed(text) : []) {
    const what = k.placeholders.find((x) => x.key === p.key)
    // Until they are known, none is wrong.
    out.push(Decoration.replace({ widget: new Badge(what?.shown ?? p.key, meaning(what), !what && k !== nothing, !state.readOnly) }).range(p.from, p.to))
  }
  for (const { from, to, mention } of k.mentions(text)) {
    const there = mention.items.length > 0
    out.push(Decoration.mark({ class: there ? 'uf-mention' : 'uf-mention bad', attributes: { title: there ? 'The agent is told where it is' : 'Its folder has no such file' } }).range(from, to))
  }
  return Decoration.set(out, true)
}

const drawn = StateField.define<DecorationSet>({
  create: draw,
  update: (v, tr) => (tr.docChanged || tr.effects.some((e) => e.is(know)) ? draw(tr.state) : v),
  provide: (f) => [
    EditorView.decorations.from(f),
    // The caret goes over a badge, and Backspace takes all of it.
    EditorView.atomicRanges.of((view) => badges(view.state.field(f))),
  ],
})
const badges = (all: DecorationSet) => all.update({ filter: (_f, _t, d) => !!d.spec.widget })

// offers come up after an @ or two braces.
function offers(c: CompletionContext) {
  const k = c.state.field(known)
  const at = c.matchBefore(/(?:^|[^\p{L}\p{N}_@/.])@[\p{L}\p{N}_./-]*$/u)
  if (at) {
    const from = at.from + at.text.indexOf('@')
    return best(from, c.pos, k.mentionable.map((m) => ({ find: m.name, label: `@${m.name}`, detail: m.about })), at.text.slice(from - at.from + 1))
  }
  const braces = c.matchBefore(/\{\{[\p{L}\p{N}_. -]*$/u)
  if (!braces || c.state.sliceDoc(braces.from - 1, braces.from) === '$') return null
  const end = c.state.sliceDoc(c.pos, c.pos + 2) === '}}' ? c.pos + 2 : c.pos
  return best(braces.from, end, k.placeholders.map((p) => ({ find: `${p.shown} ${p.name}`, label: p.shown, detail: p.known ? p.value : p.label, apply: written(p.key) })), braces.text.slice(2))
}
function best(from: number, to: number, all: (Completion & { find: string })[], typed: string) {
  const options = all.map((o) => ({ o, hit: fuzzy(typed, o.find) })).filter((x) => x.hit)
    .sort((a, b) => b.hit!.score - a.hit!.score).slice(0, 20).map(({ o: { find: _, ...o } }) => o)
  return options.length ? { from, to, options, filter: false } : null
}

// after puts the caret after a badge that is clicked.
const after = EditorView.domEventHandlers({
  click(e, view) {
    const el = (e.target as Element).closest?.('.uf-placeholder')
    const p = el && placed(view.state.doc.toString()).find((p) => p.from === view.posAtDOM(el))
    if (!p) return false
    view.dispatch({ selection: { anchor: p.to } })
    view.focus()
    return true
  },
})

// What is dropped would stay selected, and the next letter take its place.
const dropped = EditorState.transactionFilter.of((tr) =>
  (tr.isUserEvent('input.drop') || tr.isUserEvent('move.drop')) && !tr.newSelection.main.empty
    ? [tr, { selection: { anchor: tr.newSelection.main.to }, sequential: true }]
    : tr)

export function editor(parent: HTMLElement, o: { text: string; readonly: boolean; label: string; hint: string; onchange: (text: string) => void }): EditorView {
  return new EditorView({
    parent,
    state: EditorState.create({
      doc: o.text,
      extensions: [
        known, drawn, after, dropped, history(), drawSelection(), dropCursor(), EditorView.lineWrapping, empty(o.hint),
        EditorState.readOnly.of(o.readonly), EditorView.editable.of(!o.readonly),
        EditorView.contentAttributes.of({ 'aria-label': o.label, 'aria-multiline': 'true', autocapitalize: 'sentences', ...(o.readonly && { tabindex: '0' }) }),
        autocompletion({ override: [offers], icons: false }),
        // Escape closes the offers, not the dialog around.
        Prec.highest(keymap.of([{ key: 'Escape', run: closeCompletion, stopPropagation: true }, { key: 'Tab', run: acceptCompletion }])),
        keymap.of([...completionKeymap, ...historyKeymap, ...defaultKeymap]),
        EditorView.updateListener.of((u) => { if (u.docChanged) o.onchange(u.state.doc.toString()) }),
      ],
    }),
  })
}

// insert puts something at the caret, apart from the word before it.
export function insert(view: EditorView, what: string) {
  const { from, to } = view.state.selection.main
  const before = view.state.sliceDoc(from - 1, from)
  const text = from > 0 && !/[\s(["'“„]/.test(before) ? ` ${what}` : what
  view.dispatch({ changes: { from, to, insert: text }, selection: { anchor: from + text.length }, scrollIntoView: true, userEvent: 'input' })
  view.focus()
}
