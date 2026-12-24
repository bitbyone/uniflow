<script lang="ts">
  // Adds a repository skills or documents are read from.
  import { createMutation } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { value } from '#lib/dom.ts'
  import Dialog from '#lib/ui/Dialog.svelte'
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
</script>

<Dialog title={kind === 'skill' ? 'Add a repository with skills' : 'Add a repository with documents'} bind:open {onclose}
  onsubmit={() => add.mutate()} label="Add" busy={add.isPending} disabled={!url.trim()} error={add.error}>
  <wa-input label="Repository" required placeholder="https://github.com/owner/repo" value={url} oninput={(e: Event) => (url = value(e))}
    hint="A link to a branch or a folder works too. A private repository is read with the git login of uniflow's machine."></wa-input>
  <div class="fields">
    <wa-input label="Branch" placeholder="the default branch" value={ref} oninput={(e: Event) => (ref = value(e))}></wa-input>
    <wa-input label="Folder" placeholder="the whole repository" value={dir} oninput={(e: Event) => (dir = value(e))}></wa-input>
  </div>
  <p class="quiet small">
    {#if kind === 'skill'}
      Every folder with a SKILL.md is a skill. When the repository changes them, you see what changed and decide when to update.
    {:else}
      Every markdown file is a document. They follow the branch on their own.
    {/if}
  </p>
</Dialog>
