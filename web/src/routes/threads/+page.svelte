<script lang="ts">
  import { createQuery } from '@tanstack/svelte-query'
  import { q } from '#lib/queries.ts'
  import ThreadsPage from '#lib/ui/ThreadsPage.svelte'

  const threads = createQuery(() => q.threads())
</script>

<ThreadsPage threads={threads.data ?? []} />
