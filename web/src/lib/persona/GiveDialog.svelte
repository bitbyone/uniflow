<script lang="ts">
  // Asks how widely a thing is given; or, of one already given, moves it.
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { untrack } from 'svelte'
  import { api } from '#lib/api.ts'
  import { checked, onClosed } from '#lib/dom.ts'
  import { q } from '#lib/queries.ts'
  import { give, target, type Giving } from './give.ts'
  import { scopeOf, type Scope } from './map.ts'

  let { giving, from, persona, name, project, onclose }: {
    giving: Giving
    // The assignment to move.
    from?: { id: number; persona: string; project_id: number; always?: boolean; tools?: string[] | null }
    persona: string
    name: string
    project: number
    onclose: () => void
  } = $props()

  let open = $state(true)
  let always = $state(untrack(() => from?.always ?? false))
  const registry = createQuery(() => q.knowledge())
  const servers = createQuery(() => q.mcp())

  const scopes = $derived([
    { id: 'here' as Scope, title: `${name}, only in this project`, about: 'Nothing changes anywhere else.' },
    { id: 'team' as Scope, title: 'The whole team of this project', about: 'Every persona working here gets it.' },
    ...(giving.own ? [] : [{ id: 'everywhere' as Scope, title: `${name}, in every project`, about: 'Wherever the persona works.' }]),
  ])
  const now = $derived(from ? scopeOf(from) : undefined)
  // One given so already keeps the tools chosen for it.
  const kept = (s: Scope) => {
    const to = target(s, persona, project)
    return servers.data?.assignments?.find((a) => a.server_id === giving.id && a.persona === to.persona && a.project_id === to.project_id)?.tools
  }

  const save = createMutation(() => ({
    mutationFn: async (s: Scope) => {
      await give(giving, s, persona, project, always, from?.tools ?? kept(s) ?? null)
      if (from && s !== now) await (giving.what === 'server' ? api.unassignMCP(from.id) : api.unassign(from.id))
    },
    onSuccess: () => (open = false),
  }))
</script>

<wa-dialog label={from ? `Who gets ${giving.name}` : `Give ${giving.name}`} {open} onwa-after-hide={onClosed(onclose)} style="--width: 30rem">
  <div class="scopes">
    {#each scopes as s (s.id)}
      <button disabled={save.isPending || !registry.data || !servers.data} class:now={now === s.id} onclick={() => save.mutate(s.id)}>
        <b>{s.title}</b>
        <span class="quiet">{now === s.id ? 'As it is now.' : s.about}</span>
      </button>
    {/each}
  </div>
  {#if giving.kind === 'doc'}
    <wa-checkbox size="s" checked={always} onchange={(e: Event) => (always = checked(e))} hint="Otherwise the prompt only names it, and the agent reads it when it needs to.">Always in the prompt, whole</wa-checkbox>
  {/if}
  {#if save.error}<wa-callout variant="danger" size="s">{save.error.message}</wa-callout>{/if}
</wa-dialog>

<style>
  .scopes {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-xs);
    margin-bottom: var(--wa-space-s);
  }
  button {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    height: auto;
    margin: 0;
    padding: var(--wa-space-s);
    font: inherit;
    line-height: 1.4;
    text-align: left;
    white-space: normal;
    color: var(--wa-color-text-normal);
    background: var(--wa-color-surface-default);
    border: 1px solid var(--wa-color-surface-border);
    border-radius: var(--wa-border-radius-m);
    cursor: pointer;
  }
  button:hover,
  button:focus-visible,
  button.now {
    border-color: var(--wa-color-brand-border-loud);
  }
  button .quiet {
    font-size: var(--wa-font-size-s);
  }
</style>
