<script lang="ts">
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { onClosed, value } from '#lib/dom.ts'
  import { emoji } from '#lib/format.ts'
  import { label, offered, unoffered } from '#lib/offers.ts'
  import { q } from '#lib/queries.ts'
  import type { Offer, Persona } from '#lib/types.ts'

  const personas = createQuery(() => q.personas())
  const workers = createQuery(() => q.workers())
  // What the workers' agents offer, by agent.
  const offers = $derived(offered(workers.data ?? []))
  let editing = $state<Persona | null>(null)
  const agents = $derived([...new Set([...offers.keys(), ...(editing?.agent ? [editing.agent] : [])])].sort())
  const offer = $derived(editing ? offers.get(editing.agent) : undefined)
  const problems = $derived(editing ? unoffered(editing, offers) : [])

  // A persona's value its agent does not offer still shows, to be changed.
  const withCurrent = (list: Offer[], current: string) =>
    current && !list.some((o) => o.value === current) ? [...list, { value: current, name: `${current}, not offered` }] : list

  function pickAgent(e: Event) {
    if (!editing) return
    editing.agent = value(e)
    const o = offers.get(editing.agent)
    if (o?.asked && !o.models.some((m) => m.value === editing!.model)) editing.model = ''
    if (o?.asked && !o.efforts.some((m) => m.value === editing!.effort)) editing.effort = ''
  }

  const save = createMutation(() => ({
    mutationFn: (p: Persona) => api.savePersona(p),
    onSuccess: () => (editing = null),
  }))

  function edit(p?: Persona) {
    save.reset()
    editing = p
      ? ($state.snapshot(p) as Persona)
      : { name: '', display_name: '', icon: ':robot_face:', description: '', prompt_template: '', agent: agents[0] ?? 'claude', model: '', effort: '' }
  }

  function submit(e: SubmitEvent) {
    e.preventDefault()
    if (editing) save.mutate(editing)
  }

  type Field = 'name' | 'display_name' | 'icon' | 'agent' | 'model' | 'effort' | 'description' | 'prompt_template'
  const set = (f: Field) => (e: Event) => {
    if (editing) editing[f] = value(e)
  }
</script>

<div class="page-title">
  <h1>Personas</h1>
  <wa-button size="s" variant="brand" onclick={() => edit()}><wa-icon slot="start" name="plus"></wa-icon> New persona</wa-button>
</div>

<div class="grid">
  {#each personas.data ?? [] as p (p.name)}
    <wa-card>
      <div slot="header" class="row">
        <span class="icon">{emoji(p.icon)}</span>
        <b>{p.display_name}</b>
        <span class="quiet">{p.name}</span>
        <span class="grow"></span>
        <wa-button size="s" appearance="plain" onclick={() => edit(p)}><wa-icon name="pen" label="Edit"></wa-icon></wa-button>
      </div>
      <p class="quiet">{p.description}</p>
      {#each unoffered(p, offers) as problem (problem)}
        <wa-callout size="s" variant="warning"><wa-icon slot="icon" name="triangle-exclamation"></wa-icon>{problem}: runs take the agent's default</wa-callout>
      {/each}
      <div>
        <wa-tag size="s">{p.agent}</wa-tag>
        {#if p.model}<wa-tag size="s">{p.model}</wa-tag>{/if}
        {#if p.effort}<wa-tag size="s">{p.effort}</wa-tag>{/if}
        {#if p.updated_at}<span class="quiet">· updated <wa-relative-time date={p.updated_at} sync></wa-relative-time></span>{/if}
      </div>
    </wa-card>
  {/each}
</div>

<wa-dialog label={editing?.updated_at ? `Persona ${editing.display_name}` : 'New persona'} open={!!editing} onwa-after-hide={onClosed(() => (editing = null))} style="--width: 60rem">
  {#if editing}
    <form class="stack" onsubmit={submit}>
      <div class="cols">
        <wa-input label="Name" hint="its id; it cannot change" required readonly={!!editing.updated_at} value={editing.name} oninput={set('name')}></wa-input>
        <wa-input label="Display name" value={editing.display_name} oninput={set('display_name')}></wa-input>
        <wa-input label="Icon" hint="a Slack emoji" value={editing.icon} oninput={set('icon')}></wa-input>
        {#if agents.length}
          <wa-select label="Agent" required value={editing.agent} onchange={pickAgent}>
            {#each agents as a (a)}<wa-option value={a}>{a}{offers.has(a) ? '' : ', on no worker'}</wa-option>{/each}
          </wa-select>
        {:else}
          <wa-input label="Agent" required hint="no worker says yet which agents it has" value={editing.agent} oninput={set('agent')}></wa-input>
        {/if}
        {#if offer?.asked}
          <wa-select label="Model" value={editing.model || '-'} onchange={(e: Event) => editing && (editing.model = value(e) === '-' ? '' : value(e))}>
            <wa-option value="-">The agent's default{offer.model ? ` (${offer.model})` : ''}</wa-option>
            {#each withCurrent(offer.models, editing.model) as m (m.value)}<wa-option value={m.value}>{label(m)}</wa-option>{/each}
          </wa-select>
          <wa-select label="Effort" value={editing.effort || '-'} onchange={(e: Event) => editing && (editing.effort = value(e) === '-' ? '' : value(e))}>
            <wa-option value="-">The agent's default{offer.effort ? ` (${offer.effort})` : ''}</wa-option>
            {#each withCurrent(offer.efforts, editing.effort) as m (m.value)}<wa-option value={m.value}>{label(m)}</wa-option>{/each}
          </wa-select>
        {:else}
          <wa-input label="Model" placeholder="the agent's default" hint="Check the env on Workers to choose from what it offers"
            value={editing.model} oninput={set('model')}></wa-input>
          <wa-input label="Effort" placeholder="the agent's default" value={editing.effort} oninput={set('effort')}></wa-input>
        {/if}
      </div>
      <wa-input label="Description" value={editing.description} oninput={set('description')}></wa-input>
      <wa-textarea label="Prompt template" hint="Who the persona is and how it works; Go text/template with .Task, .Project, .Persona, .Thread and .JobToken. What it leaves out of the task, the conversation and the job token's rules, uniflow adds, and the team it is on." rows="18"
        class="code" value={editing.prompt_template} oninput={set('prompt_template')}></wa-textarea>
      {#each problems as problem (problem)}
        <wa-callout size="s" variant="warning"><wa-icon slot="icon" name="triangle-exclamation"></wa-icon>{problem}: runs take the agent's default</wa-callout>
      {/each}
      {#if save.error}<wa-callout variant="danger" size="s">{save.error.message}</wa-callout>{/if}
      <div class="row">
        <span class="quiet">New runs use it; running ones keep their prompt.</span>
        <span class="grow"></span>
        <wa-button onclick={() => (editing = null)}>Cancel</wa-button>
        <wa-button variant="brand" type="submit" loading={save.isPending}>Save</wa-button>
      </div>
    </form>
  {/if}
</wa-dialog>

<style>
  .grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(26rem, 100%), 1fr));
    gap: var(--wa-space-m);
  }
  .row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-xs);
  }
  .grow {
    flex: 1;
  }
  .icon {
    font-size: var(--wa-font-size-l);
  }
  .stack {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-s);
  }
  .cols {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(14rem, 100%), 1fr));
    gap: var(--wa-space-s);
  }
  .code::part(textarea) {
    font-family: var(--wa-font-family-code);
    font-size: var(--wa-font-size-s);
  }
</style>
