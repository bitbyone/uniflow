<script lang="ts">
  // A persona being made or changed: who it is and what runs it. What it
  // is told are its blocks.
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { untrack } from 'svelte'
  import { api } from '#lib/api.ts'
  import { value } from '#lib/dom.ts'
  import { faces, ownFace } from '#lib/format.ts'
  import { offered, unoffered } from '#lib/offers.ts'
  import { q } from '#lib/queries.ts'
  import type { Persona } from '#lib/types.ts'
  import Avatar from '#lib/ui/Avatar.svelte'
  import Dialog from '#lib/ui/Dialog.svelte'
  import { square } from './picture.ts'
  import AgentFields from './AgentFields.svelte'

  let { persona, company = false, onsaved, onclose }: { persona?: Persona; company?: boolean; onsaved?: (p: Persona) => void; onclose: () => void } = $props()

  const workers = createQuery(() => q.workers())
  const offers = $derived(offered(workers.data ?? []))
  let open = $state(true)
  let p = $state<Persona>(untrack(() => persona
    ? ($state.snapshot(persona) as Persona)
    : { name: '', display_name: '', icon: ':robot_face:', face: 'robot', description: '', company, agent: [...offers.keys()].sort()[0] ?? 'claude', model: '', effort: '' }))
  // The faces uploaded here, to go back to until it is saved.
  let own = $state<string[]>(untrack(() => (ownFace(p.face) ? [p.face] : [])))
  const settings = createQuery(() => q.settings())
  const unseen = $derived(ownFace(p.face) && settings.data?.slack.enabled && !settings.data.public_url)
  let picker = $state<HTMLInputElement>()
  const upload = createMutation(() => ({
    mutationFn: async (file: File) => api.uploadFace(await square(file)),
    onSuccess: ({ face }) => {
      if (!own.includes(face)) own.push(face)
      p.face = face
    },
  }))
  function picked(e: Event & { currentTarget: HTMLInputElement }) {
    const file = e.currentTarget.files?.[0]
    e.currentTarget.value = '' // the same one may be picked again
    if (file) upload.mutate(file)
  }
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
  busy={save.isPending || upload.isPending} error={save.error ?? upload.error} note="New runs use it; running ones keep their prompt.">
  <div class="faces" role="group" aria-label="Face">
    {#each [...faces, ...own, ''] as f (f)}
      {@const label = ownFace(f) ? 'Your picture' : f || 'The Slack emoji'}
      <button type="button" class:on={p.face === f} aria-pressed={p.face === f} aria-label={label} title={label}
        onclick={() => (p.face = f)}><Avatar large icon={p.icon} face={f} /></button>
    {/each}
    <button type="button" class="upload" aria-label="Upload a picture" title="Upload a picture" disabled={upload.isPending} onclick={() => picker?.click()}>
      <span><wa-icon name="plus"></wa-icon></span>
    </button>
    <input bind:this={picker} type="file" accept="image/*" onchange={picked} />
  </div>
  {#if unseen}
    <div class="warn small"><wa-icon name="triangle-exclamation"></wa-icon> Slack shows the emoji instead of your picture until <a href="/settings">Settings</a> have a public address.</div>
  {/if}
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

<style>
  .faces {
    display: flex;
    flex-wrap: wrap;
    gap: var(--wa-space-xs);
  }
  button {
    height: auto;
    padding: var(--wa-space-2xs);
    border: 0;
    border-radius: 16px;
    background: none;
    cursor: pointer;
  }
  button:hover {
    background: var(--uf-hover);
  }
  input {
    display: none;
  }
  .upload span {
    display: grid;
    place-items: center;
    width: var(--uf-avatar-l);
    height: var(--uf-avatar-l);
    border: 1px dashed var(--wa-color-neutral-border-normal);
    border-radius: 26.5%;
    color: var(--wa-color-text-quiet);
  }
  .on {
    box-shadow: 0 0 0 2px var(--wa-color-brand-50);
  }
</style>
