<script lang="ts">
  // A Slack channel by its name; the bubble says what it is about and
  // whether uniflow is in it. While Slack is not connected it is its ID.
  import { createQuery } from '@tanstack/svelte-query'
  import { slackLink } from '#lib/project.ts'
  import { q } from '#lib/queries.ts'
  import Pop from '#lib/ui/Pop.svelte'

  let { id, none = 'no channel' }: {
    id: string
    // What to say without one.
    none?: string
  } = $props()

  const channels = createQuery(() => q.channels())
  const c = $derived(channels.data?.find((x) => x.id === id))
  const name = $derived(c?.name ? `#${c.name}` : id)
  const link = $derived(slackLink(id))
</script>

<span class="channel">
  <wa-icon name="slack"></wa-icon>
  {#if !id}
    {none}
  {:else}
    <Pop label="Slack channel {name}">
      {#snippet trigger()}<span class="word cut">{name}</span>{/snippet}
      <div class="about">
        <div>
          <b>{name}</b>
          {#if c?.name}<div class="quiet">{c.private ? 'Private' : 'Public'} · {c.people} {c.people === 1 ? 'person' : 'people'}</div>{/if}
        </div>
        {#if c?.about}<p class="anywhere">{c.about}</p>{/if}
        {#if c?.member}
          <div><wa-icon name="circle-check" class="ok"></wa-icon> uniflow is in the channel</div>
        {:else if c}
          <div class="warn"><wa-icon name="triangle-exclamation"></wa-icon> {c.name ? 'uniflow is not in the channel' : 'uniflow does not see the channel'}: write <code>/invite @uniflow</code> there.</div>
        {:else}
          <div class="quiet">{channels.isPending ? 'Asking Slack…' : channels.error ? channels.error.message : 'Connect Slack to see its name.'}</div>
        {/if}
        <div class="end">
          <code>{id}</code><wa-copy-button value={id}></wa-copy-button>
          {#if link}<a href={link} target="_blank">Open in Slack</a>{/if}
        </div>
      </div>
    </Pop>
    {#if c && !c.member}<span class="tag warn">uniflow is not in it</span>{/if}
  {/if}
</span>

<style>
  .channel {
    display: inline-flex;
    align-items: center;
    gap: var(--wa-space-2xs);
    min-width: 0;
  }
  .word {
    border-bottom: 1px dotted currentColor;
  }
  .about {
    display: grid;
    gap: var(--wa-space-s);
    min-width: 14rem;
  }
  b {
    font-size: var(--wa-font-size-s);
    font-weight: var(--wa-font-weight-heading);
  }
  .end {
    display: flex;
    align-items: center;
    gap: var(--wa-space-2xs);
  }
  .end a {
    margin-inline-start: auto;
    font-weight: var(--wa-font-weight-semibold);
  }
  wa-copy-button {
    font-size: var(--wa-font-size-xs);
  }
</style>
