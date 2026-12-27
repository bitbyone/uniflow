<script lang="ts">
  // A folder of documents from git, as one block: which one, what texts
  // call it and when to read it. One there is changes only the latter two.
  import { untrack } from 'svelte'
  import { createMutation } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { value } from '#lib/dom.ts'
  import { sourceName } from '#lib/knowledge.ts'
  import type { Source } from '#lib/types.ts'
  import Dialog from '#lib/ui/Dialog.svelte'

  let { source, project, onclose }: { source?: Source; project: number; onclose: () => void } = $props()

  const was = untrack(() => source)
  let open = $state(true)
  let url = $state('')
  let ref = $state('')
  let dir = $state<string | null>(null)
  let name = $state(was?.name ?? '')
  let about = $state(was?.description ?? '')

  const look = createMutation(() => ({
    mutationFn: () => api.look(url.trim(), ref.trim()),
    onSuccess: (l) => choose(l.folders.some((f) => f.dir === l.dir) ? l.dir : (l.folders[0]?.dir ?? '')),
  }))
  const seen = $derived(look.data)
  const folder = $derived(seen?.folders.find((f) => f.dir === dir))
  // The nearest folder that holds what the links lead to.
  const wider = $derived.by(() => {
    if (!folder?.out_count) return undefined
    const to = folder.out.map((o) => o.to)
    return seen?.folders.filter((f) => f.dir !== folder.dir && (f.dir === '' || (folder.dir.startsWith(`${f.dir}/`) && to.every((t) => t.startsWith(`${f.dir}/`))))).at(-1)
  })
  const suggested = (d: string) => (d === '' || d === 'docs' ? (seen?.url ?? '').replace(/\.git$/, '').split(/[/:]/).at(-1)! : d.split('/').at(-1)!).replace(/[^A-Za-z0-9._-]+/g, '-')
  const label = (d: string) => (d === '' ? 'The whole repository' : `${d}/`)
  let named = $state(!!was)
  function choose(d: string) {
    dir = d
    if (!named) name = suggested(d)
  }
  // Another address is another repository.
  function typed(set: () => void) {
    set()
    look.reset()
    dir = null
  }

  const save = createMutation(() => ({
    mutationFn: async () => {
      if (was) return api.describeSource(was.id, name.trim(), about.trim())
      await api.addSource({ kind: 'doc', project_id: project, url: seen!.url, ref: seen!.ref, dir: dir!, name: name.trim(), description: about.trim() })
    },
    onSuccess: () => (open = false),
  }))
  const ready = $derived(!!was || !!folder)
</script>

<Dialog title={was ? `Folder ${was.name}` : 'Folder from git'} size="l" bind:open fresh={!was} {onclose} onsubmit={() => (ready ? save.mutate() : look.mutate())}
  label={was ? 'Save' : ready ? 'Add the folder' : 'Look inside'} busy={save.isPending || look.isPending} disabled={was || ready ? !name.trim() : !url.trim()} error={save.error ?? look.error}>
  {#if was}
    <p class="quiet small">{sourceName(was)} · {was.ref || 'default branch'}</p>
  {:else}
    <wa-input label="Repository" required placeholder="https://github.com/owner/repo" value={url} oninput={(e: Event) => typed(() => (url = value(e)))}
      hint="A link to a branch or a folder works too. A private repository is read with the git login of uniflow's machine."></wa-input>
    <wa-input label="Branch" placeholder="the default branch" value={ref} oninput={(e: Event) => typed(() => (ref = value(e)))}></wa-input>
  {/if}
  {#if seen}
    {#if seen.folders.length}
      <div class="folders" role="radiogroup" aria-label="Folder">
        {#each seen.folders as f (f.dir)}
          <button type="button" role="radio" aria-checked={f.dir === dir} class:on={f.dir === dir} style="--deep: {f.dir ? f.dir.split('/').length : 0}" onclick={() => choose(f.dir)}>
            <wa-icon name="folder"></wa-icon><span class="grow anywhere">{f.dir ? `${f.dir.split('/').at(-1)}/` : 'The whole repository'}</span>
            <span class="quiet num">{f.docs}</span>
          </button>
        {/each}
      </div>
    {:else}
      <p class="warn small">There is no markdown file in it.</p>
    {/if}
    {#if folder}
      {#if folder.out_count}
        <wa-callout size="s" variant="warning">
          <div class="stack tight">
            <span>{folder.out_count === 1 ? 'One link leads' : `${folder.out_count} links lead`} out of {label(folder.dir)}. An agent can follow {folder.out_count === 1 ? 'it' : 'them'} only when it is given what is there too.</span>
            <ul>{#each folder.out.slice(0, 5) as o (`${o.from}>${o.to}`)}<li class="anywhere">{o.from} → {o.to}</li>{/each}{#if folder.out_count > 5}<li>and {folder.out_count - 5} more</li>{/if}</ul>
            {#if wider}<div><wa-button size="s" onclick={() => choose(wider.dir)}>Take {wider.dir ? `all of ${wider.dir}/` : 'the whole repository'}</wa-button></div>{/if}
          </div>
        </wa-callout>
      {:else if !seen.unread && folder.dir}
        <p class="quiet small"><wa-icon name="circle-check"></wa-icon> No link leads out of it.</p>
      {/if}
    {/if}
  {/if}
  {#if ready}
    <wa-input label="Name" required value={name} hint="Texts name it by @{name || 'name'}.{was ? ' Those that do keep up when it changes.' : ''}" oninput={(e: Event) => { name = value(e); named = true }}></wa-input>
    <wa-input label="What it is about and when to read it" placeholder="How the API works: read it before you change an endpoint" value={about}
      hint="In a prompt the folder takes one line, with this." oninput={(e: Event) => (about = value(e))}></wa-input>
  {/if}
</Dialog>

<style>
  .folders {
    display: grid;
    max-height: 16rem;
    overflow-y: auto;
    padding: var(--wa-space-2xs);
    background: var(--uf-sunken);
    border-radius: var(--uf-radius-control);
  }
  button {
    display: flex;
    align-items: center;
    gap: var(--wa-space-xs);
    width: 100%;
    height: auto;
    min-height: 34px;
    padding: var(--wa-space-2xs) var(--wa-space-s) var(--wa-space-2xs) calc(var(--wa-space-s) + var(--deep) * var(--wa-space-m));
    border: 0;
    border-radius: var(--uf-radius-chip);
    background: none;
    color: inherit;
    font: inherit;
    font-size: var(--wa-font-size-s);
    text-align: start;
    cursor: pointer;
  }
  button:hover {
    background: var(--uf-hover);
  }
  .on {
    background: var(--uf-active-fill);
    color: var(--uf-active-text);
  }
  button wa-icon {
    font-size: var(--uf-icon-s);
  }
  ul {
    margin: 0;
    padding-inline-start: 1.2em;
  }
</style>
