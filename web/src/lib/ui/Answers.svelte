<script lang="ts">
  // The answers an agent offers to its question, to press; children are
  // what else one can do, after them.
  import type { Snippet } from 'svelte'
  import type { Question } from '#lib/types.ts'

  let { question, onanswer, busy = false, children }: { question: Question; onanswer: (question: Question, option: string) => void; busy?: boolean; children?: Snippet } = $props()

  const options = $derived(question.options ?? [])
</script>

{#if options.some((o) => o.detail)}
  <div class="stack tight">
    {#each options as o (o.label)}
      <div class="choice">
        <div class="grow"><b>{o.label}</b>{#if o.detail}<div class="detail quiet small">{o.detail}</div>{/if}</div>
        <wa-button size="s" disabled={busy} onclick={() => onanswer(question, o.label)}>Choose</wa-button>
      </div>
    {/each}
    <div>{@render children?.()}</div>
  </div>
{:else}
  <div class="row tight">
    {#each options as o, i (o.label)}
      <wa-button size="s" variant={i === 0 ? 'brand' : undefined} disabled={busy} onclick={() => onanswer(question, o.label)}>{o.label}</wa-button>
    {/each}
    {@render children?.()}
  </div>
{/if}

<style>
  b {
    font-weight: var(--wa-font-weight-heading);
  }
  .choice {
    display: flex;
    align-items: flex-start;
    gap: var(--wa-space-s);
    padding: var(--wa-space-s);
    border-radius: var(--uf-radius-control);
    box-shadow: var(--uf-shadow-control);
  }
  .detail {
    margin-top: var(--wa-space-3xs);
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }
</style>
