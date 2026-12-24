<script lang="ts">
  // The persona's agent, model and effort, changed where it is used.
  import { createMutation } from '@tanstack/svelte-query'
  import { untrack } from 'svelte'
  import { api } from '#lib/api.ts'
  import type { Persona } from '#lib/types.ts'
  import AgentFields from './AgentFields.svelte'

  let { persona, note }: { persona: Persona; note: string } = $props()

  const was = untrack(() => persona)
  let agent = $state(was.agent)
  let model = $state(was.model)
  let effort = $state(was.effort)
  const changed = $derived(agent !== persona.agent || model !== persona.model || effort !== persona.effort)
  const save = createMutation(() => ({ mutationFn: () => api.savePersona({ ...persona, agent, model, effort }) }))
</script>

<form onsubmit={(e) => { e.preventDefault(); save.mutate() }}>
  <p>{note}</p>
  <AgentFields bind:agent bind:model bind:effort />
  {#if save.error}<wa-callout variant="danger" size="s">{save.error.message}</wa-callout>{/if}
  <wa-button size="s" variant="brand" type="submit" disabled={!changed} loading={save.isPending}>Save</wa-button>
</form>

<style>
  form {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-s);
  }
  p {
    margin: var(--wa-space-2xs) 0 0;
    font-size: var(--wa-font-size-s);
  }
</style>
