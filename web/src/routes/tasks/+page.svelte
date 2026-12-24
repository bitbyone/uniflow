<script lang="ts">
  import { createQuery } from '@tanstack/svelte-query'
  import { q } from '#lib/queries.ts'
  import TasksPage from '#lib/ui/TasksPage.svelte'

  const tasks = createQuery(() => q.tasks())
</script>

<TasksPage tasks={tasks.data ?? []} />
