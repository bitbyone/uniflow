<script lang="ts">
  // The persona's agent, model and effort, changed where it is used.
  import { createMutation } from '@tanstack/svelte-query'
  import { untrack } from 'svelte'
  import { api } from '#lib/api.ts'
  import type { Persona } from '#lib/types.ts'
  import FormActions from '#lib/ui/FormActions.svelte'
  import AgentFields from './AgentFields.svelte'

  let { persona, note }: { persona: Persona; note: string } = $props()

  const was = untrack(() => persona)
  let agent = $state(was.agent)
  let model = $state(was.model)
  let effort = $state(was.effort)
  const changed = $derived(agent !== persona.agent || model !== persona.model || effort !== persona.effort)
  const save = createMutation(() => ({ mutationFn: () => api.savePersona({ ...persona, agent, model, effort }) }))
</script>

<form class="stack tight" onsubmit={(e) => { e.preventDefault(); save.mutate() }}>
  <p class="small">{note}</p>
  <AgentFields bind:agent bind:model bind:effort />
  <FormActions busy={save.isPending} disabled={!changed} error={save.error} />
</form>
