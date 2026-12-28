// A phone's keyboard covers the page and shrinks nothing but what is seen
// of it. While it is up, the root says how much that is, for a dialog to
// fit in, and what is written in is brought to the top of its dialog.
import { read, write } from './prefs.svelte.ts'

// Until when it is awaited.
let awaited = 0
let fitted = () => {}
// Whether one came up in this page, or was awaited in vain.
let came: boolean | undefined

// How tall it was the last time, kept for the next page too: one that comes
// over what is written in has the phone throw the page about. A phone held
// the other way has another. The first ever is taken for half of the screen.
const key = () => `uniflow-keyboard-${innerWidth}`
function tall(): number {
  const known = Number(read(key(), '0'))
  if (known) return known
  return came === undefined && matchMedia('(pointer: coarse)').matches ? innerHeight / 2 : 0
}

// awaitKeyboard gives what is about to be written in its place over the
// keyboard before the keyboard is up, so that it does not jump there.
export function awaitKeyboard() {
  const root = document.documentElement
  const keyboard = tall()
  if (!keyboard || keyboard > innerHeight - 120 || root.dataset.keyboard) return
  root.dataset.keyboard = 'compose'
  root.style.setProperty('--uf-seen', `${innerHeight - keyboard}px`)
  awaited = Date.now() + 700
  setTimeout(() => fitted(), 750)
}

export function aboveKeyboard(): () => void {
  const seen = window.visualViewport
  if (!seen) return () => {}
  const root = document.documentElement
  const writes = 'wa-input, wa-textarea, textarea, [contenteditable=true]'
  let next = 0
  let settled: ReturnType<typeof setTimeout>

  function fit(lift: boolean) {
    const at = document.activeElement?.closest<HTMLElement>(writes)
    // Zoomed in, less is seen with no keyboard too.
    const up = !!at && innerHeight - seen!.height * seen!.scale > 120
    if (!up) {
      if (Date.now() < awaited) return
      if (awaited) came ??= false
      delete root.dataset.keyboard
      for (const p of ['--uf-seen', '--uf-seen-top']) root.style.removeProperty(p)
      return
    }
    // The composer has its own place; what is under it stays as it is.
    root.dataset.keyboard = at.matches('textarea') ? 'compose' : 'up'
    came = true
    // Once it has stopped moving.
    clearTimeout(settled)
    settled = setTimeout(() => {
      const keyboard = Math.round(innerHeight - seen!.height * seen!.scale)
      if (keyboard > 120) write(key(), String(keyboard))
    }, 300)
    root.style.setProperty('--uf-seen', `${seen!.height}px`)
    root.style.setProperty('--uf-seen-top', `${seen!.offsetTop}px`)
    if (!lift || !at.closest('wa-dialog') || at.closest('[data-full]')) return
    cancelAnimationFrame(next)
    next = requestAnimationFrame(() => (at.closest('[data-field]') ?? at).scrollIntoView({ block: 'start' }))
  }

  const resized = () => fit(true)
  const moved = () => fit(false)
  fitted = moved
  seen.addEventListener('resize', resized)
  seen.addEventListener('scroll', moved)
  document.addEventListener('focusin', resized)
  return () => {
    seen.removeEventListener('resize', resized)
    seen.removeEventListener('scroll', moved)
    document.removeEventListener('focusin', resized)
  }
}
