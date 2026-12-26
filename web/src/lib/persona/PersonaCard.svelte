<script lang="ts">
  // A persona: who it is, the agent it runs as, and what is wrong with
  // that.
  import type { Snippet } from 'svelte'
  import type { Persona } from '#lib/types.ts'
  import Avatar from '#lib/ui/Avatar.svelte'
  import Card from '#lib/ui/Card.svelte'

  let { persona: p, lead = false, quiet = false, problems = [], note, href, actions, children }: {
    persona: Persona
    lead?: boolean
    // One that is only offered.
    quiet?: boolean
    problems?: string[]
    // More about it, beside its agent.
    note?: Snippet
    // What its blocks are, when that is the card's only way on.
    href?: string
    actions?: Snippet
    children?: Snippet
  } = $props()
</script>

<div class={['persona', { faded: quiet }]}>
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
        {#if href}<a class="more" {href}>Blocks ›</a>{/if}
      </div>
      {#each problems as problem (problem)}
        <div class="warn small"><wa-icon name="triangle-exclamation"></wa-icon> {problem}</div>
      {/each}
      {@render children?.()}
    </div>
  </Card>
</div>

<style>
  /* Those in a row are as tall, and end with the same line. */
  .persona {
    display: grid;
  }
  .persona :global(.card),
  .persona :global(.card > .body) {
    display: flex;
    flex-direction: column;
  }
  .persona :global(.card > .body),
  .persona :global(.card > .body > .stack) {
    flex: 1;
  }
  .persona :global(.card > .body > .stack > :last-child) {
    margin-top: auto;
  }
  .faded {
    opacity: 0.7;
  }
</style>
