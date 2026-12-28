// morph zooms something out of where something else is, or back into it.
export async function morph(el: Element, there: DOMRect, back = false): Promise<void> {
  const here = el.getBoundingClientRect()
  if (!there.width || !here.width || matchMedia('(prefers-reduced-motion: reduce)').matches) return
  const away = { transformOrigin: '0 0', transform: `translate(${there.x - here.x}px, ${there.y - here.y}px) scale(${there.width / here.width}, ${there.height / here.height})` }
  const home = { transformOrigin: '0 0', transform: 'none' }
  await el.animate(back ? [home, away] : [away, home], timing(back)).finished.catch(() => {})
}

// What comes or goes with it.
export const timing = (back = false): KeyframeAnimationOptions => ({ duration: back ? 200 : 260, easing: 'cubic-bezier(0.2, 0.8, 0.2, 1)', fill: back ? 'forwards' : 'none' })
