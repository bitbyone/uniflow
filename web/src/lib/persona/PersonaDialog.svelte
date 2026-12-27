<script lang="ts">
  // A persona being made or changed: who it is and what runs it. What it
  // is told are its blocks.
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { untrack } from 'svelte'
  import { api } from '#lib/api.ts'
  import { value } from '#lib/dom.ts'
  import { offered, unoffered } from '#lib/offers.ts'
  import { q } from '#lib/queries.ts'
  import type { Persona } from '#lib/types.ts'
  import Dialog from '#lib/ui/Dialog.svelte'
  import AgentFields from './AgentFields.svelte'
  import FacePicker from './FacePicker.svelte'

  let { persona, company = false, onsaved, onclose }: { persona?: Persona; company?: boolean; onsaved?: (p: Persona) => void; onclose: () => void } = $props()

  const workers = createQuery(() => q.workers())
  const offers = $derived(offered(workers.data ?? []))
  let open = $state(true)
  let p = $state<Persona>(untrack(() => persona
    ? ($state.snapshot(persona) as Persona)
    : { name: '', display_name: '', icon: ':robot_face:', face: 'robot', description: '', company, agent: [...offers.keys()].sort()[0] ?? 'claude', model: '', effort: '' }))
  // One the workers do not offer runs all the same.
  const problems = $derived(unoffered(p, offers).map((problem) => `${problem}: runs take the agent's default`))

  const save = createMutation(() => ({
    mutationFn: () => api.savePersona(p),
    onSuccess: (saved) => {
      open = false
      onsaved?.(saved)
    },
  }))
  type Field = 'name' | 'display_name' | 'icon' | 'description'
  const set = (f: Field) => (e: Event) => (p[f] = value(e))
</script>

<Dialog title={persona ? `Persona ${persona.display_name}` : company ? 'New company agent' : 'New persona'} size="l" bind:open {onclose} onsubmit={() => save.mutate()}
  busy={save.isPending} error={save.error} note="New runs use it; running ones keep their prompt.">
  <FacePicker bind:face={p.face} icon={p.icon} />
  <div class="fields">
    <wa-input label="Name" hint="Its id; it cannot change." required readonly={!!persona} value={p.name} oninput={set('name')}></wa-input>
    <wa-input label="Display name" value={p.display_name} oninput={set('display_name')}></wa-input>
    <wa-input label="Slack emoji" hint="Its picture when it has no face." value={p.icon} oninput={set('icon')}></wa-input>
    <AgentFields bind:agent={p.agent} bind:model={p.model} bind:effort={p.effort} />
  </div>
  <wa-input label="Description" hint="What it is for; the lead of a team picks by it." value={p.description} oninput={set('description')}></wa-input>
  {#if !persona}<p class="quiet small">{company ? 'It works in rooms, never in a project, and stays so. ' : ''}What it is told, you give it next, as its blocks.</p>{/if}
  {#each problems as problem (problem)}
    <div class="warn small"><wa-icon name="triangle-exclamation"></wa-icon> {problem}</div>
  {/each}
</Dialog>
