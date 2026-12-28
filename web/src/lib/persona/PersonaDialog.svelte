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
  import Full from '#lib/ui/Full.svelte'
  import AgentFields from './AgentFields.svelte'
  import FacePicker from './FacePicker.svelte'
  import OwnSlackApp from './OwnSlackApp.svelte'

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
    // A line in the list of a team, however it was written.
    mutationFn: () => api.savePersona({ ...p, description: p.description.replace(/\s+/g, ' ').trim() }),
    onSuccess: (saved) => {
      open = false
      onsaved?.(saved)
    },
  }))
  // A new one's id follows its name until the person writes their own.
  let ownID = false
  const idOf = (name: string) =>
    name.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^[^a-z]+/, '').slice(0, 32).replace(/-$/, '')
  function named(e: Event) {
    p.display_name = value(e)
    if (!persona && !ownID) p.name = idOf(p.display_name)
  }
  function identified(e: Event) {
    p.name = value(e)
    ownID = p.name !== ''
  }
  type Field = 'icon' | 'description'
  const set = (f: Field) => (e: Event) => (p[f] = value(e))
</script>

<Dialog title={persona ? `Persona ${persona.display_name}` : company ? 'New company agent' : 'New persona'} size="l" bind:open fresh={!persona} {onclose} onsubmit={() => save.mutate()}
  busy={save.isPending} error={save.error} note="New runs use it; running ones keep their prompt.">
  <FacePicker bind:face={p.face} icon={p.icon} />
  <div class="fields">
    <wa-input label="Name" required placeholder="Security reviewer" value={p.display_name} oninput={named}></wa-input>
    <wa-input label="ID" hint={persona ? 'It cannot change.' : 'Lower case letters, digits and dashes; it cannot change later.'} required={!persona} disabled={!!persona} value={p.name} oninput={identified}></wa-input>
    <wa-input label="Slack emoji" hint="Its picture when it has no face." value={p.icon} oninput={set('icon')}></wa-input>
    <AgentFields bind:agent={p.agent} bind:model={p.model} bind:effort={p.effort} />
  </div>
  <Full label="Description">
    <wa-textarea label="Description" hint="What it is for: its team knows it by this, and the lead picks by it. How it works, you say in its blocks." rows="2" resize="auto"
      value={p.description} oninput={set('description')}></wa-textarea>
  </Full>
  {#if persona}<OwnSlackApp {persona} />{/if}
  {#if !persona}<p class="quiet small">{company ? 'It works in rooms, never in a project, and stays so. ' : ''}What it is told, you give it next, as its blocks.</p>{/if}
  {#each problems as problem (problem)}
    <div class="warn small"><wa-icon name="triangle-exclamation"></wa-icon> {problem}</div>
  {/each}
</Dialog>
