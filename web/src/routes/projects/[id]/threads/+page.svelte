<script lang="ts">
  import { createQuery } from '@tanstack/svelte-query'
  import { q } from '#lib/queries.ts'
  import ThreadsPage from '#lib/ui/ThreadsPage.svelte'

  let { data } = $props()

  const projects = createQuery(() => q.projects())
  const threads = createQuery(() => q.projectThreads(data.id))
  const project = $derived(projects.data?.find((p) => p.id === data.id))
</script>

{#if project}<ThreadsPage threads={threads.data ?? []} {project} />{/if}
