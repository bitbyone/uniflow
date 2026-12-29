<script lang="ts">
  // Go to a thread, a project or a page by a few letters of its name; ⌘K
  // from anywhere.
  import { goto } from '$app/navigation'
  import { createQuery } from '@tanstack/svelte-query'
  import { onClosed, value } from '#lib/dom.ts'
  import { q } from '#lib/queries.ts'

  const threads = createQuery(() => q.threads())
  const projects = createQuery(() => q.projects())

  let shown = $state(false)
  let text = $state('')
  let at = $state(0)
  let field = $state<HTMLElement>()

  const pages = [
    ['Projects', '/projects', 'folder-open'], ['All threads', '/threads', 'message'], ['Company', '/company', 'building'], ['Personas', '/company/personas', 'robot'], ['Rooms', '/company/rooms', 'comments'], ['Blocks', '/company/blocks', 'layer-group'],
    ['Plans', '/plans', 'clipboard-list'], ['Workers', '/workers', 'server'], ['Settings', '/settings', 'gear'],
  ]
  const all = $derived([
    ...(projects.data ?? []).map((p) => ({ label: p.name, kind: p.room ? 'Room' : 'Project', href: `/projects/${p.id}`, icon: p.room ? 'comments' : 'folder' })),
    ...pages.map(([label, href, icon]) => ({ label, kind: 'Page', href, icon })),
    ...(threads.data ?? []).map((t) => ({ label: `#${t.id} ${t.title}`, kind: 'Thread', href: `/threads/${t.id}`, icon: 'message' })),
  ])
  const found = $derived.by(() => {
    const words = text.toLowerCase().split(/\s+/).filter(Boolean)
    return all.filter((x) => words.every((w) => x.label.toLowerCase().includes(w))).slice(0, 10)
  })

  function open() {
    text = ''
    at = 0
    shown = true
  }

  function go(href?: string) {
    if (!href) return
    shown = false
    void goto(href)
  }

  function key(e: KeyboardEvent) {
    if (e.key === 'ArrowDown') at = Math.min(at + 1, found.length - 1)
    else if (e.key === 'ArrowUp') at = Math.max(at - 1, 0)
    else if (e.key === 'Enter') go(found[at]?.href)
    else return
    e.preventDefault()
  }
</script>

<svelte:window onkeydown={(e) => {
  if (e.key !== 'k' || !(e.metaKey || e.ctrlKey)) return
  e.preventDefault()
  open()
}} />

<button type="button" class="open" onclick={open}><wa-icon name="magnifying-glass"></wa-icon><span>Search…</span><kbd>⌘K</kbd></button>

<wa-dialog label="Search" without-header light-dismiss open={shown} onwa-after-show={() => field?.focus()} onwa-after-hide={onClosed(() => (shown = false))} style="--width: var(--uf-dialog-m)">
  {#if shown}
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div class="stack tight" onkeydown={key}>
      <wa-input data-live bind:this={field} placeholder="A thread, a project or a page" value={text} oninput={(e: Event) => {
        text = value(e)
        at = 0
      }}><wa-icon slot="start" name="magnifying-glass"></wa-icon></wa-input>
      <div class="found">
        {#each found as f, i (f.href)}
          <a href={f.href} class:on={i === at} onmouseenter={() => (at = i)} onclick={() => (shown = false)}>
            <wa-icon name={f.icon}></wa-icon><span class="cut grow">{f.label}</span><span class="quiet tiny">{f.kind}</span>
          </a>
        {:else}
          <p class="quiet small">Nothing by that name.</p>
        {/each}
      </div>
    </div>
  {/if}
</wa-dialog>

<style>
  .open {
    display: flex;
    flex: none;
    align-items: center;
    gap: var(--uf-space-sm);
    width: 230px;
    height: 32px;
    min-height: 0;
    margin: 0 0 0 auto;
    padding: 0 var(--wa-space-s);
    border: none;
    border-radius: var(--uf-radius-control);
    background: var(--uf-card);
    box-shadow: var(--uf-shadow-control);
    color: var(--wa-color-text-quiet);
    font: inherit;
    font-size: var(--wa-font-size-s);
    line-height: 1;
    cursor: pointer;
  }
  .open:hover {
    background: var(--uf-hover);
  }
  .open wa-icon:has(+ *) {
    margin: 0;
    font-size: var(--uf-icon-s);
    opacity: 1;
  }
  kbd {
    margin-inline-start: auto;
    padding: var(--wa-space-3xs) var(--wa-space-2xs);
    border: 1px solid var(--uf-line);
    border-radius: 4px;
    background: none;
    box-shadow: none;
    color: inherit;
    font-family: inherit;
    font-size: var(--wa-font-size-2xs);
  }
  .found {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-3xs);
    min-height: 12rem;
  }
  .found a {
    display: flex;
    align-items: center;
    gap: var(--wa-space-s);
    height: 34px;
    padding: 0 var(--wa-space-s);
    border-radius: var(--uf-radius-control);
    color: var(--wa-color-text-normal);
    font-size: var(--wa-font-size-s);
    text-decoration: none;
  }
  .found a.on {
    background: var(--uf-idle-fill);
  }
  .found wa-icon {
    color: var(--wa-color-text-quiet);
  }
  .found p {
    padding: var(--wa-space-s);
  }
  @media (max-width: 700px) {
    .open {
      position: relative;
      width: 32px;
      justify-content: center;
    }
    /* Seen as 32, and 44 for a finger. */
    .open::after {
      content: '';
      position: absolute;
      inset: -6px;
    }
    .open span,
    kbd {
      display: none;
    }
  }
</style>
