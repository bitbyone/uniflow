<script lang="ts">
  // Shows a skill or a document; one written in uniflow is edited here, and
  // a new one (id 0) written.
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { onClosed, value } from '#lib/dom.ts'
  import { q } from '#lib/queries.ts'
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

  function submit(e: SubmitEvent) {
    e.preventDefault()
    save.mutate()
  }
</script>

<wa-dialog label={item.data?.name ?? (kind === 'skill' ? 'Write a skill' : 'Write a document')} {open} onwa-after-hide={onClosed(onclose)} style="--width: 60rem">
  {#if item.error}
    <wa-callout variant="danger" size="s">{item.error.message}</wa-callout>
  {:else if !loaded}
    <wa-spinner></wa-spinner>
  {:else if own}
    <form onsubmit={submit}>
      {#if kind === 'doc'}
        <wa-input label="Name" required placeholder="conventions.md" value={name} oninput={(e: Event) => (name = value(e))}></wa-input>
      {/if}
      <wa-textarea class="code" label={kind === 'skill' ? 'SKILL.md' : 'Text'} required rows="20" value={text} oninput={(e: Event) => (text = value(e))}
        hint={kind === 'skill' ? 'Its name and description are in the front matter; the agent decides by the description when to use it.' : 'Markdown.'}></wa-textarea>
      {#if save.error}<wa-callout variant="danger" size="s">{save.error.message}</wa-callout>{/if}
      <div class="row">
        <span class="quiet grow">New runs use it; running ones keep what they got.</span>
        <wa-button onclick={() => (open = false)}>Cancel</wa-button>
        <wa-button variant="brand" type="submit" loading={save.isPending}>Save</wa-button>
      </div>
    </form>
  {:else if item.data}
    <p class="quiet">{item.data.description}</p>
    {#if item.data.files.length > 1}
      <wa-select size="s" label="File" value={shown?.path} onchange={(e: Event) => (file = value(e))}>
        {#each item.data.files as f (f.path)}<wa-option value={f.path}>{f.path}</wa-option>{/each}
      </wa-select>
    {/if}
    <pre>{shown?.text || (shown?.size ? `Not text, ${shown.size} bytes.` : 'Empty.')}</pre>
  {/if}
</wa-dialog>

<style>
  form {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-s);
  }
  p {
    margin-top: 0;
  }
  .row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-xs);
  }
  .grow {
    flex: 1;
  }
  .code::part(textarea) {
    font-family: var(--wa-font-family-code);
    font-size: var(--wa-font-size-s);
  }
  pre {
    max-height: 60vh;
    overflow: auto;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    font-size: var(--wa-font-size-s);
  }
</style>
