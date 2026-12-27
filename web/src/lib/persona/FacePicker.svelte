<script lang="ts">
  // The face of a persona: one uniflow brings, a picture the person
  // uploaded, for this persona or another, or none, its emoji.
  import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query'
  import { untrack } from 'svelte'
  import { api } from '#lib/api.ts'
  import { faces, faceURL, ownFace } from '#lib/format.ts'
  import { keys, q } from '#lib/queries.ts'
  import Avatar from '#lib/ui/Avatar.svelte'
  import { confirmed } from '#lib/ui/confirm.svelte.ts'
  import ErrorNote from '#lib/ui/ErrorNote.svelte'
  import PictureDialog from './PictureDialog.svelte'
  import { load } from './picture.ts'

  let { face = $bindable(), icon }: { face: string; icon: string } = $props()

  const client = useQueryClient()
  const uploaded = createQuery(() => q.faces())
  const personas = createQuery(() => q.personas())
  const settings = createQuery(() => q.settings())
  const own = $derived(uploaded.data ?? (ownFace(face) ? [face] : []))
  const unseen = $derived(ownFace(face) && settings.data?.slack.enabled && !settings.data.public_url)

  // The picture being placed. What a face made here was cut from is kept
  // while the dialog is open, to place it anew.
  let placing = $state.raw<HTMLImageElement>()
  let picker = $state<HTMLInputElement>()
  const from = new Map<string, HTMLImageElement>()
  $effect(() => () => from.forEach((img) => URL.revokeObjectURL(img.src)))

  const having = (f: string) => (personas.data ?? []).filter((p) => p.face === f).map((p) => p.display_name)

  const place = createMutation(() => ({ mutationFn: load, onSuccess: (img: HTMLImageElement) => (placing = img) }))
  const upload = createMutation(() => ({
    mutationFn: api.uploadFace,
    onSuccess: async (made) => {
      const was = face
      if (placing) from.set(made.face, placing)
      face = made.face
      // Placed again before anyone had it: the first try goes.
      if (placing === from.get(was) && was !== face && !having(was).length) await api.removeFace(was)
      placing = undefined
      await client.invalidateQueries({ queryKey: keys.faces })
    },
  }))
  const remove = createMutation(() => ({
    mutationFn: api.removeFace,
    onSuccess: async (_, gone) => {
      if (face === gone) face = ''
      await client.invalidateQueries({ queryKey: keys.faces })
    },
  }))

  function picked(e: Event & { currentTarget: HTMLInputElement }) {
    const file = e.currentTarget.files?.[0]
    e.currentTarget.value = '' // the same one may be picked again
    if (file) place.mutate(URL.createObjectURL(file))
  }
  function again() {
    const img = untrack(() => from.get(face))
    if (img) placing = img
    else place.mutate(faceURL(face))
  }
  async function ask() {
    const who = having(face)
    const lines = [who.length ? `${who.join(', ')} will have the emoji instead.` : 'No persona has it.']
    if (await confirmed({ title: 'Delete this picture?', lines, label: 'Delete', danger: true })) remove.mutate(face)
  }
</script>

<div class="faces" role="group" aria-label="Face">
  {#each [...faces, ...own, ''] as f (f)}
    {@const label = ownFace(f) ? 'Your picture' : f || 'The Slack emoji'}
    <button type="button" class:on={face === f} aria-pressed={face === f} aria-label={label} title={label} onclick={() => (face = f)}><Avatar large {icon} face={f} /></button>
  {/each}
  <button type="button" class="upload" aria-label="Upload a picture" title="Upload a picture" disabled={place.isPending} onclick={() => picker?.click()}>
    <span><wa-icon name="plus"></wa-icon></span>
  </button>
  <input bind:this={picker} type="file" accept="image/*" onchange={picked} />
</div>
{#if ownFace(face)}
  <div class="row tight">
    <wa-button size="s" loading={place.isPending} onclick={again}><wa-icon slot="start" name="pen"></wa-icon> Place it again</wa-button>
    <wa-button size="s" variant="danger" appearance="plain" loading={remove.isPending} onclick={ask}><wa-icon slot="start" name="trash"></wa-icon> Delete</wa-button>
  </div>
{/if}
{#if unseen}
  <div class="warn small"><wa-icon name="triangle-exclamation"></wa-icon> Slack shows the emoji instead of your picture until <a href="/settings">Settings</a> have a public address.</div>
{/if}
<ErrorNote error={place.error ?? remove.error} />

{#if placing}
  <PictureDialog img={placing} busy={upload.isPending} error={upload.error} onuse={(png) => upload.mutate(png)} onclose={() => (placing = undefined)} />
{/if}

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
