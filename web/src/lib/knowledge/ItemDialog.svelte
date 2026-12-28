<script lang="ts">
  // Shows a skill or a document; one written in uniflow is edited here, and
  // a new one (id 0) written.
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import TextEditor from '#lib/blocks/TextEditor.svelte'
  import { value } from '#lib/dom.ts'
  import { q } from '#lib/queries.ts'
  import Dialog from '#lib/ui/Dialog.svelte'
  import Full from '#lib/ui/Full.svelte'
  import ErrorNote from '#lib/ui/ErrorNote.svelte'
  import type { Item, KnowledgeKind } from '#lib/types.ts'

  let { id, kind, project, onsaved, onclose }: { id: number; kind: KnowledgeKind; project: number; onsaved?: (i: Item) => void; onclose: () => void } = $props()

  const starter = '---\nname: my-skill\ndescription: What it does, and when to use it.\n---\n\n# My skill\n\n'

  let open = $state(true)
  let name = $state('')
  let text = $state('')
  let file = $state('')
  let loaded = $state(false)

  const item = createQuery(() => ({ ...q.item(id), enabled: id > 0 }))
  const own = $derived(!id || item.data?.source_id === 0)
  const shown = $derived(item.data?.files.find((f) => f.path === file) ?? item.data?.files[0])
  // The text being written is the person's, whatever is refetched.
  $effect(() => {
    if (loaded || (id && !item.data)) return
    loaded = true
    name = item.data?.name ?? ''
    text = item.data ? (item.data.files[0]?.text ?? '') : kind === 'skill' ? starter : ''
  })

  const save = createMutation(() => ({
    mutationFn: () => api.writeItem({ id, kind, project_id: item.data?.project_id ?? project, name: name.trim(), text }),
    onSuccess: (i) => {
      open = false
      onsaved?.(i)
    },
  }))
</script>

<Dialog title={item.data?.name ?? (kind === 'skill' ? 'Write a skill' : 'Write a document')} size="xl" bind:open fresh={!id} {onclose}
  onsubmit={own && loaded ? () => save.mutate() : undefined} busy={save.isPending} error={save.error} disabled={kind === 'doc' && !text.trim()} note="New runs use it; running ones keep what they got.">
  <ErrorNote error={item.error} />
  {#if !loaded && !item.error}
    <wa-spinner></wa-spinner>
  {:else if own}
    {#if kind === 'doc'}
      <wa-input label="Name" required placeholder="conventions.md" value={name} oninput={(e: Event) => (name = value(e))}></wa-input>
    {/if}
    {#if kind === 'skill'}
      <Full label="SKILL.md">
        <wa-textarea class="code" label="SKILL.md" required rows="20" value={text} oninput={(e: Event) => (text = value(e))}
          hint="Its name and description are in the front matter; the agent decides by the description when to use it."></wa-textarea>
      </Full>
    {:else}
      <TextEditor bind:text project={item.data?.project_id ?? project} fills={false} label="Text" hint="Markdown; @ names another document or a skill." />
    {/if}
  {:else if item.data}
    <p class="quiet">{item.data.description}</p>
    {#if item.data.files.length > 1}
      <wa-select label="File" value={shown?.path} onchange={(e: Event) => (file = value(e))}>
        {#each item.data.files as f (f.path)}<wa-option value={f.path}>{f.path}</wa-option>{/each}
      </wa-select>
    {/if}
    <pre class="wrap">{shown?.text || (shown?.size ? `Not text, ${shown.size} bytes.` : 'Empty.')}</pre>
  {/if}
</Dialog>

<style>
  pre {
    max-height: 60vh;
  }
</style>
