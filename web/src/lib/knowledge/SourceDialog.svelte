<script lang="ts">
  // Adds a repository skills or documents are read from.
  import { createMutation } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { onClosed, value } from '#lib/dom.ts'
  import type { KnowledgeKind } from '#lib/types.ts'

  let { kind, project, onclose }: { kind: KnowledgeKind; project: number; onclose: () => void } = $props()

  let open = $state(true)
  let url = $state('')
  let ref = $state('')
  let dir = $state('')

  const add = createMutation(() => ({
    mutationFn: () => api.addSource({ kind, project_id: project, url: url.trim(), ref: ref.trim(), dir: dir.trim() }),
    onSuccess: () => (open = false),
  }))

  function submit(e: SubmitEvent) {
    e.preventDefault()
    add.mutate()
  }
</script>

<wa-dialog label={kind === 'skill' ? 'Add a repository with skills' : 'Add a repository with documents'} {open} onwa-after-hide={onClosed(onclose)} style="--width: 38rem">
  <form onsubmit={submit}>
    <wa-input label="Repository" required placeholder="https://github.com/owner/repo" value={url} oninput={(e: Event) => (url = value(e))}
      hint="A link to a branch or a folder works too. A private repository is read with the git login of uniflow's machine."></wa-input>
    <div class="cols">
      <wa-input label="Branch" placeholder="the default branch" value={ref} oninput={(e: Event) => (ref = value(e))}></wa-input>
      <wa-input label="Folder" placeholder="the whole repository" value={dir} oninput={(e: Event) => (dir = value(e))}></wa-input>
    </div>
    <p class="quiet">
      {#if kind === 'skill'}
        Every folder with a SKILL.md is a skill. When the repository changes them, you see what changed and decide when to update.
      {:else}
        Every markdown file is a document. They follow the branch on their own.
      {/if}
    </p>
    {#if add.error}<wa-callout variant="danger" size="s">{add.error.message}</wa-callout>{/if}
    <div class="row">
      <wa-button onclick={() => (open = false)}>Cancel</wa-button>
      <wa-button variant="brand" type="submit" loading={add.isPending} disabled={!url.trim()}>Add</wa-button>
    </div>
  </form>
</wa-dialog>

<style>
  form {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-s);
  }
  p {
    margin: 0;
  }
  .cols {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(14rem, 100%), 1fr));
    gap: var(--wa-space-s);
  }
  .row {
    display: flex;
    justify-content: flex-end;
    gap: var(--wa-space-xs);
  }
</style>
