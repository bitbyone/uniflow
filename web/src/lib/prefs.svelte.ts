// The person's preferences in this browser: theme and devtools.
export type Theme = 'system' | 'light' | 'dark'

function read(key: string, fallback: string): string {
  try {
    return localStorage.getItem(key) ?? fallback
  } catch {
    return fallback
  }
}

function write(key: string, value: string) {
  try {
    localStorage.setItem(key, value)
  } catch {
    // private mode: it lasts for this page only
  }
}

export const prefs = $state({
  theme: read('uniflow-theme', 'system') as Theme,
  devtools: read('uniflow-devtools', 'off') === 'on' || new URLSearchParams(location.search).has('devtools'),
})

const dark = matchMedia('(prefers-color-scheme: dark)')

export function applyTheme() {
  const isDark = prefs.theme === 'dark' || (prefs.theme === 'system' && dark.matches)
  document.documentElement.classList.toggle('wa-dark', isDark)
  document.documentElement.classList.toggle('wa-light', !isDark)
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
