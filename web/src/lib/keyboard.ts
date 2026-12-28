// A phone's keyboard covers the page and shrinks nothing but what is seen
// of it. While it is up, the root says how much that is, for a dialog to
// fit in, and what is written in is brought to the top of its dialog.

// How much was seen over it the last time, and until when it is awaited.
let last = 0
let awaited = 0
let fitted = () => {}

// awaitKeyboard gives what is about to be written in its place over the
// keyboard before the keyboard is up, so that it does not jump there.
export function awaitKeyboard() {
  const root = document.documentElement
  if (!last || last > innerHeight || root.dataset.keyboard) return
  root.dataset.keyboard = 'compose'
  root.style.setProperty('--uf-seen', `${last}px`)
  awaited = Date.now() + 700
  setTimeout(() => fitted(), 750)
}

export function aboveKeyboard(): () => void {
  const seen = window.visualViewport
  if (!seen) return () => {}
  const root = document.documentElement
  const writes = 'wa-input, wa-textarea, textarea, [contenteditable=true]'
  let next = 0

  function fit(lift: boolean) {
    const at = document.activeElement?.closest<HTMLElement>(writes)
    // Zoomed in, less is seen with no keyboard too.
    const up = !!at && innerHeight - seen!.height * seen!.scale > 120
    if (!up) {
      if (Date.now() < awaited) return
      delete root.dataset.keyboard
      for (const p of ['--uf-seen', '--uf-seen-top']) root.style.removeProperty(p)
      return
    }
    // The composer has its own place; what is under it stays as it is.
    root.dataset.keyboard = at.matches('textarea') ? 'compose' : 'up'
    last = seen!.height
    root.style.setProperty('--uf-seen', `${last}px`)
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
