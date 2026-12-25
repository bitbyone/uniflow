<script lang="ts">
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { value } from '#lib/dom.ts'
  import { offered, unoffered } from '#lib/offers.ts'
  import { q } from '#lib/queries.ts'
  import AgentFields from '#lib/persona/AgentFields.svelte'
  import PersonaCard from '#lib/persona/PersonaCard.svelte'
  import type { Persona } from '#lib/types.ts'
  import Dialog from '#lib/ui/Dialog.svelte'
  import IconButton from '#lib/ui/IconButton.svelte'
  import Page from '#lib/ui/Page.svelte'

  const personas = createQuery(() => q.personas())
  const workers = createQuery(() => q.workers())
  // What the workers' agents offer, by agent.
  const offers = $derived(offered(workers.data ?? []))
  let editing = $state<Persona | null>(null)
  let open = $state(false)
  // One the workers do not offer runs all the same.
  const problems = (p: Persona) => unoffered(p, offers).map((problem) => `${problem}: runs take the agent's default`)

  const save = createMutation(() => ({
    mutationFn: (p: Persona) => api.savePersona(p),
    onSuccess: () => (open = false),
  }))

  function edit(p?: Persona) {
    save.reset()
    open = true
    editing = p
      ? ($state.snapshot(p) as Persona)
      : { name: '', display_name: '', icon: ':robot_face:', description: '', prompt_template: '', agent: [...offers.keys()].sort()[0] ?? 'claude', model: '', effort: '' }
  }

  type Field = 'name' | 'display_name' | 'icon' | 'description' | 'prompt_template'
  const set = (f: Field) => (e: Event) => {
    if (editing) editing[f] = value(e)
  }
</script>

<Page title="Personas" subtitle="Who works on tasks: each an agent with a role of its own">
  {#snippet actions()}<wa-button href="/personas/texts"><wa-icon slot="start" name="industry"></wa-icon> What uniflow says</wa-button>
    <wa-button variant="brand" onclick={() => edit()}><wa-icon slot="start" name="plus"></wa-icon> New persona</wa-button>{/snippet}

  <div class="cards">
    {#each personas.data ?? [] as p (p.name)}
      <PersonaCard persona={p} problems={problems(p)}>
        {#snippet actions()}<IconButton icon="pen" label="Edit" onclick={() => edit(p)} />{/snippet}
        {#snippet note()}{#if p.updated_at}updated <wa-relative-time date={p.updated_at} sync></wa-relative-time>{/if}{/snippet}
      </PersonaCard>
    {/each}
  </div>
</Page>

{#if editing}
  <Dialog title={editing.updated_at ? `Persona ${editing.display_name}` : 'New persona'} size="xl" bind:open onclose={() => (editing = null)}
    onsubmit={() => editing && save.mutate(editing)} busy={save.isPending} error={save.error} note="New runs use it; running ones keep their prompt.">
    <div class="fields">
      <wa-input label="Name" hint="Its id; it cannot change." required readonly={!!editing.updated_at} value={editing.name} oninput={set('name')}></wa-input>
      <wa-input label="Display name" value={editing.display_name} oninput={set('display_name')}></wa-input>
      <wa-input label="Icon" hint="A Slack emoji." value={editing.icon} oninput={set('icon')}></wa-input>
      <AgentFields bind:agent={editing.agent} bind:model={editing.model} bind:effort={editing.effort} />
    </div>
    <wa-input label="Description" hint="What it is for; the lead of a team picks by it." value={editing.description} oninput={set('description')}></wa-input>
    <wa-textarea label="Prompt template" hint="Who the persona is and how it works; Go text/template with .Task, .Project, .Persona, .Thread and .JobToken. What it leaves out of the task, the conversation and the job token's rules, uniflow adds: see What uniflow says." rows="18"
      class="code" value={editing.prompt_template} oninput={set('prompt_template')}></wa-textarea>
    {#each problems(editing) as problem (problem)}
      <div class="warn small"><wa-icon name="triangle-exclamation"></wa-icon> {problem}</div>
    {/each}
  </Dialog>
{/if}
