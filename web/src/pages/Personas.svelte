<script lang="ts">
  import { onDestroy } from 'svelte'
  import { api } from '../lib/api'
  import { refetching } from '../lib/live.svelte'
  import { ago, emoji } from '../lib/format'
  import type { Persona } from '../lib/types'

  let personas = $state<Persona[]>([])
  let editing = $state<Persona | null>(null)
  let error = $state('')
  let saved = $state('')

  const stop = refetching(async () => {
    personas = (await api.personas()) ?? []
  }, (e) => e.kind === 'config.updated')
  onDestroy(stop)

  function edit(p?: Persona) {
    error = saved = ''
    editing = p ? structuredClone($state.snapshot(p)) : {
      name: '', display_name: '', icon: ':robot_face:', description: '', prompt_template: '', agent: 'claude', model: '', effort: '',
    }
  }

  async function save(ev: SubmitEvent) {
    ev.preventDefault()
    if (!editing) return
    try {
      const p = await api.savePersona(editing)
      saved = `Saved ${p.display_name}. New runs use it; running ones keep their prompt.`
      editing = null
    } catch (e) {
      error = (e as Error).message
    }
  }
</script>

<div class="row" style="margin-bottom:16px">
  <h1 class="grow" style="margin:0">Personas</h1>
  <button class="primary" onclick={() => edit()}>New persona</button>
</div>
{#if saved}<p class="muted">{saved}</p>{/if}

{#if editing}
  <form class="panel stack" onsubmit={save} style="margin-bottom:16px">
    <div class="cols">
      <label>Name (id)<input bind:value={editing.name} required readonly={!!editing.updated_at} /></label>
      <label>Display name<input bind:value={editing.display_name} /></label>
      <label>Icon (Slack emoji)<input bind:value={editing.icon} /></label>
      <label>Agent<input bind:value={editing.agent} required placeholder="claude, codex, copilot, opencode" /></label>
      <label>Model<input bind:value={editing.model} placeholder="the agent's default" /></label>
      <label>Effort<input bind:value={editing.effort} placeholder="low … max" /></label>
    </div>
    <label>Description<input bind:value={editing.description} /></label>
    <label>
      Prompt template: Go text/template with .Task, .Project, .Persona, .Thread and .JobToken
      <textarea class="mono" rows="18" bind:value={editing.prompt_template}></textarea>
    </label>
    {#if error}<p class="error">{error}</p>{/if}
    <div class="row"><button class="primary">Save</button><button type="button" onclick={() => (editing = null)}>Cancel</button></div>
  </form>
{/if}

<div class="grid">
  {#each personas as p (p.name)}
    <div class="panel stack">
      <div class="row">
        <span style="font-size:20px">{emoji(p.icon)}</span>
        <b>{p.display_name}</b>
        <span class="muted small">{p.name}</span>
        <span class="grow"></span>
        <button onclick={() => edit(p)}>Edit</button>
      </div>
      <div class="muted">{p.description}</div>
      <div class="small">{p.agent}{p.model ? ` · ${p.model}` : ''}{p.effort ? ` · ${p.effort}` : ''} <span class="muted">· updated {ago(p.updated_at)}</span></div>
    </div>
  {/each}
</div>

<style>
  .cols { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(180px, 100%), 1fr)); gap: 12px; }
  .grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(340px, 100%), 1fr)); gap: 16px; }
</style>
