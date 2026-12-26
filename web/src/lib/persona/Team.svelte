<script lang="ts">
  // Who is on a team, as faces over each other; the bubble says their
  // names, who leads and what each runs as.
  import type { members } from '#lib/project.ts'
  import Avatar from '#lib/ui/Avatar.svelte'
  import Pop from '#lib/ui/Pop.svelte'

  let { team }: { team: ReturnType<typeof members> } = $props()

  const most = 5
  const shown = $derived(team.slice(0, most))
  const nameOf = (m: (typeof team)[number]) => m.persona?.display_name ?? m.name
</script>

<Pop label="The team: {team.map(nameOf).join(', ')}">
  {#snippet trigger()}
    <span class="faces">
      {#each shown as m (m.name)}<span class="face"><Avatar small icon={m.persona?.icon} face={m.persona?.face} /></span>{/each}
      {#if team.length > most}<span class="face rest num">+{team.length - most}</span>{/if}
    </span>
  {/snippet}
  <ul class="plain">
    {#each team as m (m.name)}
      <li>
        <Avatar small icon={m.persona?.icon} face={m.persona?.face} />
        <b>{nameOf(m)}</b>
        {#if m.lead}<span class="tag brand">Lead</span>{/if}
        <span class="quiet agent">{m.persona ? `${m.persona.agent}${m.persona.model ? ` · ${m.persona.model}` : ''}` : 'no such persona'}</span>
      </li>
    {/each}
  </ul>
</Pop>

<style>
  .faces {
    display: flex;
    align-items: center;
  }
  /* A line of the card around each keeps them apart. */
  .face {
    display: grid;
    border-radius: 6.5px;
    box-shadow: 0 0 0 1.5px var(--uf-card);
    background: var(--uf-card);
  }
  .face + .face {
    margin-inline-start: calc(-1 * var(--wa-space-3xs));
  }
  .rest {
    place-items: center;
    min-width: 22px;
    height: var(--uf-avatar-s);
    padding: 0 var(--wa-space-2xs);
    background: var(--uf-block-open);
    color: var(--wa-color-text-quiet);
    font-size: var(--wa-font-size-2xs);
    font-weight: var(--wa-font-weight-semibold);
  }
  ul {
    display: grid;
    gap: var(--uf-space-sm);
  }
  li {
    display: flex;
    align-items: center;
    gap: var(--uf-space-sm);
  }
  b {
    font-weight: var(--wa-font-weight-semibold);
  }
  .agent {
    margin-inline-start: auto;
    padding-inline-start: var(--wa-space-m);
  }
</style>
