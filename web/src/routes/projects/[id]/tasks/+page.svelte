<script lang="ts">
  import { createQuery } from '@tanstack/svelte-query'
  import { q } from '#lib/queries.ts'
  import TasksPage from '#lib/ui/TasksPage.svelte'

  let { data } = $props()

  const projects = createQuery(() => q.projects())
  const tasks = createQuery(() => q.projectTasks(data.id))
  const project = $derived(projects.data?.find((p) => p.id === data.id))
</script>

{#if project}<TasksPage tasks={tasks.data ?? []} {project} />{/if}
