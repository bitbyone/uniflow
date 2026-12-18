// Web Awesome's elements are used straight in templates.
declare module 'svelte/elements' {
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  interface SvelteHTMLElements extends Record<`wa-${string}`, any> {}
}

export {}
