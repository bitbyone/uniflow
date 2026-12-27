<script lang="ts">
  // Adds a repository skills are read from.
  import { createMutation } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { value } from '#lib/dom.ts'
  import Dialog from '#lib/ui/Dialog.svelte'

  let { project, onclose }: { project: number; onclose: () => void } = $props()

  let open = $state(true)
  let url = $state('')
  let ref = $state('')
  let dir = $state('')

  const add = createMutation(() => ({
    mutationFn: () => api.addSource({ kind: 'skill', project_id: project, url: url.trim(), ref: ref.trim(), dir: dir.trim() }),
    onSuccess: () => (open = false),
  }))
</script>

<Dialog title="Skills from git" bind:open fresh {onclose}
  onsubmit={() => add.mutate()} label="Add" busy={add.isPending} disabled={!url.trim()} error={add.error}>
  <wa-input label="Repository" required placeholder="https://github.com/owner/repo" value={url} oninput={(e: Event) => (url = value(e))}
    hint="A link to a branch or a folder works too. A private repository is read with the git login of uniflow's machine."></wa-input>
  <div class="fields">
    <wa-input label="Branch" placeholder="the default branch" value={ref} oninput={(e: Event) => (ref = value(e))}></wa-input>
    <wa-input label="Folder" placeholder="the whole repository" value={dir} oninput={(e: Event) => (dir = value(e))}></wa-input>
  </div>
  <p class="quiet small">
    Every folder with a SKILL.md is a skill. When the repository changes them, you see what changed and decide when to update.
  </p>
</Dialog>
