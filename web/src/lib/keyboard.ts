// A phone's keyboard covers the page and shrinks nothing but what is seen
// of it. While it is up, the root says how much that is, for a dialog to
// fit in, and what is written in is brought to the top of its dialog.
export function aboveKeyboard(): () => void {
  const seen = window.visualViewport
  if (!seen) return () => {}
  const root = document.documentElement
  const writes = 'wa-input, wa-textarea, [contenteditable=true]'
  let next = 0

  function fit(lift: boolean) {
    const at = document.activeElement?.closest<HTMLElement>(writes)
    // Zoomed in, less is seen with no keyboard too.
    const up = !!at && innerHeight - seen!.height * seen!.scale > 120
    if (!up) {
      delete root.dataset.keyboard
      for (const p of ['--uf-seen', '--uf-seen-top']) root.style.removeProperty(p)
      return
    }
    root.dataset.keyboard = 'up'
    root.style.setProperty('--uf-seen', `${seen!.height}px`)
    root.style.setProperty('--uf-seen-top', `${seen!.offsetTop}px`)
    if (!lift || !at.closest('wa-dialog') || at.closest('[data-full]')) return
    cancelAnimationFrame(next)
    next = requestAnimationFrame(() => (at.closest('[data-field]') ?? at).scrollIntoView({ block: 'start' }))
  }

  const resized = () => fit(true)
  const moved = () => fit(false)
  seen.addEventListener('resize', resized)
  seen.addEventListener('scroll', moved)
  document.addEventListener('focusin', resized)
  return () => {
    seen.removeEventListener('resize', resized)
    seen.removeEventListener('scroll', moved)
    document.removeEventListener('focusin', resized)
  }
}
