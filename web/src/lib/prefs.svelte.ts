// The person's preferences in this browser: theme, devtools, the menu and
// the project they are in.
export type Theme = 'system' | 'light' | 'dark'
// How much of the menu is kept beside the page.
export type Menu = 'full' | 'icons' | 'hidden'

export function read(key: string, fallback: string): string {
  try {
    return localStorage.getItem(key) ?? fallback
  } catch {
    return fallback
  }
}

export function write(key: string, value: string) {
  try {
    localStorage.setItem(key, value)
  } catch {
    // private mode: it lasts for this page only
  }
}

export const prefs = $state({
  theme: read('uniflow-theme', 'system') as Theme,
  devtools: read('uniflow-devtools', 'off') === 'on' || new URLSearchParams(location.search).has('devtools'),
  // Whether a text shows its placeholders' values, not their keys.
  values: read('uniflow-values', 'off') === 'on',
  menu: read('uniflow-menu', 'full') as Menu,
  // 0 for all projects.
  project: Number(read('uniflow-project', '0')) || 0,
})

const dark = matchMedia('(prefers-color-scheme: dark)')

export function applyTheme() {
  const isDark = prefs.theme === 'dark' || (prefs.theme === 'system' && dark.matches)
  document.documentElement.classList.toggle('wa-dark', isDark)
  document.documentElement.classList.toggle('wa-light', !isDark)
  // A phone's bar over the page, as the page's top (--uf-top).
  document.querySelector<HTMLMetaElement>('meta[name=theme-color]')!.content = isDark ? '#322d3c' : '#eaeffe'
}
dark.addEventListener('change', applyTheme)

export function setTheme(t: Theme) {
  prefs.theme = t
  write('uniflow-theme', t)
  applyTheme()
}

export function toggleDevtools() {
  prefs.devtools = !prefs.devtools
  write('uniflow-devtools', prefs.devtools ? 'on' : 'off')
}

export function setMenu(m: Menu) {
  prefs.menu = m
  write('uniflow-menu', m)
}

export function setValues(on: boolean) {
  prefs.values = on
  write('uniflow-values', on ? 'on' : 'off')
}

export function setProject(id: number) {
  if (prefs.project === id) return
  prefs.project = id
  write('uniflow-project', String(id))
}
