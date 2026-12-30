// Writing on a phone or a tablet. A field of a form is small there, and the
// keyboard takes half of the screen, so its text is written in a frame of its own
// right above the keyboard (Composer.svelte, in the layout). The field has
// every letter as if it were written in it.
import { flushSync } from 'svelte'
import { awaitKeyboard } from '#lib/keyboard.ts'

export type Field = HTMLElement & {
  value: string | null
  label: string
  hint: string
  placeholder: string
  type?: string
  readonly: boolean
  disabled: boolean
  maxlength?: number
}

export const writing = $state<{ in: Field | null }>({ in: null })

// A button beside a text leaves it the focus, and with it the keyboard.
export const keepFocus = (e: MouseEvent) => e.preventDefault()

export const onPhone = () => matchMedia('(max-width: 700px)').matches
// Where a finger writes, on a keyboard on the screen.
export const onTouch = () => onPhone() || matchMedia('(pointer: coarse)').matches

// compose opens the frame for a field, and says whether it did. Not for a
// secret, a number, or a field that shows what it finds as one writes
// (data-live).
export function compose(field: Field): boolean {
  if (!onTouch() || field.readonly || field.disabled || 'live' in field.dataset) return false
  if (field.matches('wa-input') && (field.type ?? 'text') !== 'text') return false
  awaitKeyboard()
  // At once: a phone brings its keyboard up only for a focus that comes
  // with the tap.
  flushSync(() => (writing.in = field))
  return true
}
