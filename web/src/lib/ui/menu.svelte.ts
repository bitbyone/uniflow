// The menu (Sidebar.svelte): as large as the person keeps it beside the
// page, and whole over the page for as long as they pick in it. A phone has
// it only over the page.
import { MediaQuery } from 'svelte/reactivity'
import { prefs } from '#lib/prefs.svelte.ts'

export const phone = new MediaQuery('max-width: 700px')

export const menu = $state({ open: false })

// Whether it is over the page, or would be, and not beside it.
export const isOver = () => phone.current || menu.open || prefs.menu === 'hidden'

// swipes opens it by a swipe from the left and puts it away by one back:
// first what is over the page, then a step at a time.
export function swipes(smaller: () => void): () => void {
  let from: { x: number; y: number; opens: boolean; closes: boolean } | null = null

  function start(e: TouchEvent) {
    from = null
    const at = e.target as Element
    if (e.touches.length > 1 || at.closest('wa-dialog, dialog, wa-input, wa-textarea, [contenteditable=true], [draggable=true]')) return
    const { clientX: x, clientY: y } = e.touches[0]
    // The very edge is the system's, for going back.
    from = { x, y, opens: x < 80 && !scrolls(at), closes: menu.open || !!at.closest('[data-menu]') }
  }
  function end(e: TouchEvent) {
    if (!from) return
    const { x, y, opens, closes } = from
    from = null
    const { clientX, clientY } = e.changedTouches[0]
    const across = clientX - x
    if (Math.abs(across) < 50 || Math.abs(clientY - y) > Math.abs(across) / 2) return
    if (across > 0 && opens && (isOver() || prefs.menu === 'icons')) menu.open = true
    else if (across < 0 && closes) {
      if (menu.open) menu.open = false
      else if (!phone.current) smaller()
    }
  }
  const lost = () => (from = null)

  document.addEventListener('touchstart', start, { passive: true })
  document.addEventListener('touchend', end)
  document.addEventListener('touchcancel', lost)
  return () => {
    document.removeEventListener('touchstart', start)
    document.removeEventListener('touchend', end)
    document.removeEventListener('touchcancel', lost)
  }
}

// Whether a swipe there scrolls something sideways, as a wide table.
function scrolls(at: Element | null): boolean {
  for (; at && at !== document.body; at = at.parentElement) {
    if (at.scrollWidth > at.clientWidth && /auto|scroll/.test(getComputedStyle(at).overflowX)) return true
  }
  return false
}
