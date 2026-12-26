<script lang="ts">
  // A persona: who it is, the agent it runs as, and what is wrong with
  // that.
  import type { Snippet } from 'svelte'
  import type { Persona } from '#lib/types.ts'
  import Avatar from '#lib/ui/Avatar.svelte'
  import Card from '#lib/ui/Card.svelte'

  let { persona: p, lead = false, quiet = false, problems = [], note, actions, children }: {
    persona: Persona
    lead?: boolean
    // One that is only offered.
    quiet?: boolean
    problems?: string[]
    // More about it, beside its agent.
    note?: Snippet
    actions?: Snippet
    children?: Snippet
  } = $props()
</script>

<div class={{ faded: quiet }}>
  <Card {actions}>
    {#snippet head()}
      <Avatar icon={p.icon} face={p.face} />
      <h2>{p.display_name}</h2>
      {#if lead}<span class="tag brand">Lead</span>{/if}
      <span class="quiet small">{p.name}</span>
    {/snippet}
    <div class="stack tight">
      <p class="quiet small">{p.description || 'No description.'}</p>
      <div class="row tight small quiet">
        <span class="tag">{p.agent}</span>
        <span class="tag">{p.model || 'default model'}</span>
        {#if p.effort}<span class="tag">{p.effort}</span>{/if}
        {@render note?.()}
      </div>
      {#each problems as problem (problem)}
        <div class="warn small"><wa-icon name="triangle-exclamation"></wa-icon> {problem}</div>
      {/each}
      {@render children?.()}
    </div>
  </Card>
</div>

<style>
  .faded {
    opacity: 0.7;
  }
</style>
