<script lang="ts">
  // A persona's own Slack app: made, or taken away, at once.
  import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { keys, q } from '#lib/queries.ts'
  import type { Persona } from '#lib/types.ts'
  import { confirmed } from '#lib/ui/confirm.svelte.ts'
  import ErrorNote from '#lib/ui/ErrorNote.svelte'

  let { persona }: { persona: Persona } = $props()

  const client = useQueryClient()
  const settings = createQuery(() => q.settings())
  const apps = createQuery(() => q.slackApps())
  const app = $derived(apps.data?.find((a) => a.persona === persona.name))
  const fresh = () => client.invalidateQueries({ queryKey: keys.slackApps })
  // What was done before it failed is kept.
  const give = createMutation(() => ({ mutationFn: () => api.giveSlackApp(persona.name), onSettled: fresh }))
  const take = createMutation(() => ({ mutationFn: () => api.takeSlackApp(persona.name), onSettled: fresh }))

  async function ask() {
    const lines = [`@${app?.name} is gone from Slack. ${persona.display_name} posts through uniflow again.`]
    if (await confirmed({ title: 'Take its Slack app away?', lines, label: 'Take it away', danger: true })) take.mutate()
  }
</script>

{#if settings.data?.slack.enabled && apps.data}
  <div class="row tight">
    <wa-icon name="slack"></wa-icon>
    {#if app?.bot_user}
      <span class="grow">In Slack it is <b>@{app.name}</b>, with an app of its own.</span>
      <wa-button size="s" variant="danger" appearance="plain" loading={take.isPending} onclick={ask}>Take it away</wa-button>
    {:else if settings.data.slack.user_token_set}
      <span class="grow quiet">{app ? 'Its Slack app is made, but not installed yet.' : 'With a Slack app of its own, people mention it by name.'}</span>
      <wa-button size="s" loading={give.isPending} onclick={() => give.mutate()}>{app ? 'Install it' : 'Give it a Slack app'}</wa-button>
    {:else}
      <span class="grow quiet small">To mention it by name in Slack, first give uniflow a user token in <a href="/settings">Settings</a>.</span>
    {/if}
  </div>
  <ErrorNote error={give.error ?? take.error} />
{/if}
