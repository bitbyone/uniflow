import adapter from '@sveltejs/adapter-static'
import { sveltekit } from '@sveltejs/kit/vite'
import { defineConfig } from 'vite'

// An SPA: SvelteKit for routing and load, built into dist/ with
// index.html as the fallback, and embedded in uniflow. `pnpm dev`
// proxies the API to a control plane on :8080.
export default defineConfig({
  plugins: [
    sveltekit({
      adapter: adapter({ pages: 'dist', assets: 'dist', fallback: 'index.html' }),
      // Web Awesome's elements are interactive themselves; Svelte cannot
      // know that of custom elements.
      compilerOptions: {
        warningFilter: (w) => !(w.code.startsWith('a11y') && w.message.includes('<wa-')),
      },
    }),
  ],
  server: { proxy: { '/api': 'http://127.0.0.1:8080', '/avatars': 'http://127.0.0.1:8080' } },
})
