<script lang="ts">
  // A link in a text that opens a channel in Slack.
  import { createQuery } from '@tanstack/svelte-query'
  import { q } from '#lib/queries.ts'
  import { openInSlack } from './link.ts'

  let { channel }: { channel: string } = $props()

  const channels = createQuery(() => q.channels())
</script>

{#each openInSlack(channels.data, channel) as a (a.href)}<a href={a.href} target={a.target}>{a.label}</a>{/each}
