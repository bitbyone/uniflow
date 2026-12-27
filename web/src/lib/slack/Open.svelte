<script lang="ts">
  // Opens a channel, or a thread in it, in Slack.
  import { createQuery } from '@tanstack/svelte-query'
  import { q } from '#lib/queries.ts'
  import { slackLink } from './link.ts'

  let { channel, thread = '', plain = false }: {
    channel: string
    thread?: string
    // A link in a text, not a button.
    plain?: boolean
  } = $props()

  const channels = createQuery(() => q.channels())
  const href = $derived(slackLink(channel, thread, channels.data?.find((c) => c.id === channel)))
  // An app takes the person away itself; a tab for it would stay empty.
  const target = $derived(href.startsWith('https:') ? '_blank' : undefined)
</script>

{#if href}
  {#if plain}
    <a {href} {target}>Open in Slack</a>
  {:else}
    <wa-button {href} {target}><wa-icon slot="start" name="slack"></wa-icon> Open in Slack</wa-button>
  {/if}
{/if}
