<script lang="ts">
  // The MCP servers there are, which of their tools agents may use, and
  // whom they are given to.
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { goto } from '$app/navigation'
  import { page } from '$app/state'
  import { api } from '#lib/api.ts'
  import type { Target } from '#lib/knowledge.ts'
  import { isChanged, isNew, needsSignIn, usable } from '#lib/mcp.ts'
  import { q } from '#lib/queries.ts'
  import type { MCPServer } from '#lib/types.ts'
  import PartDialog from './PartDialog.svelte'
  import ServerDialog from './ServerDialog.svelte'
  import Targets from './Targets.svelte'
  import ToolsDialog from './ToolsDialog.svelte'

  let { project, targets, search, adding = $bindable() }: { project: number; targets: Target[]; search: string; adding: boolean } = $props()

  const registry = createQuery(() => q.mcp())
  const servers = $derived((registry.data?.servers ?? []).filter((s) => s.project_id === 0 || s.project_id === project))
  const shown = $derived(servers
    .filter((s) => `${s.name} ${s.url} ${s.tools.map((t) => t.name).join(' ')}`.toLowerCase().includes(search.trim().toLowerCase()))
    .sort((a, b) => b.project_id - a.project_id || a.name.localeCompare(b.name)))
  const assignments = $derived(registry.data?.assignments ?? [])
  const gifts = $derived(assignments.flatMap((a) => {
    const s = servers.find((s) => s.id === a.server_id)
    if (!s) return []
    const has = s.tools.filter((t) => usable(t) && (!a.tools || a.tools.includes(t.name))).map((t) => t.name)
    return [{ ...a, name: s.name, about: has.join(', ') || 'No tool: agents do not get it', extent: a.tools ? `${has.length} of ${s.tools.filter(usable).length} tools` : 'all allowed tools' }]
  }))

  // A sign-in comes back with the server to go on with, or what went wrong.
  const back = page.url.searchParams
  const refused = back.get('error') ?? ''
  let choosing = $state(Number(back.get('server')) || 0)
  let editing = $state(0)
  // The assignment whose tools are chosen.
  let part = $state(0)
  if (back.has('kind')) void goto(page.url.pathname, { replaceState: true })
  const choosingServer = $derived(servers.find((s) => s.id === choosing))
  const editingServer = $derived(servers.find((s) => s.id === editing))

  const partOf = $derived(assignments.find((a) => a.id === part))
  const partServer = $derived(servers.find((s) => s.id === partOf?.server_id))
  const partName = $derived(targets.find((t) => t.persona === partOf?.persona && t.project_id === partOf.project_id)?.name ?? '')

  const act = createMutation(() => ({ mutationFn: (f: () => Promise<unknown>) => f() }))
  const check = createMutation(() => ({ mutationFn: (id: number) => api.checkMCP(id) }))
  const signIn = createMutation(() => ({
    mutationFn: (id: number) => api.signInToMCP(id),
    onSuccess: ({ url }) => location.assign(url),
  }))
  const error = $derived(act.error ?? check.error ?? signIn.error ?? registry.error)

  let dragged = $state<MCPServer | null>(null)
  function drag(e: DragEvent, s: MCPServer) {
    e.dataTransfer?.setData('text/plain', s.name)
    dragged = s
  }
  // One who has it already keeps the tools chosen for them.
  function give(s: MCPServer, to: Target) {
    if (assignments.some((a) => a.server_id === s.id && a.persona === to.persona && a.project_id === to.project_id)) return
    act.mutate(() => api.assignMCP({ server_id: s.id, persona: to.persona, project_id: to.project_id, tools: null }))
  }
  function drop(to: Target) {
    if (dragged) give(dragged, to)
    dragged = null
  }
  // Giving by the menu, for a keyboard or a phone.
  function picked(s: MCPServer, e: Event) {
    const to = targets[Number((e as CustomEvent<{ item: { value: string } }>).detail.item.value)]
    if (to) give(s, to)
  }
  function remove(s: MCPServer) {
    if (confirm(`Remove ${s.name}? Whoever it is given to loses it now.`)) act.mutate(() => api.removeMCP(s.id))
  }
  function added(s: MCPServer) {
    if (!needsSignIn(s)) choosing = s.id
  }
</script>

{#if refused && !signIn.isPending}<wa-callout class="top" variant="danger" size="s">{refused}</wa-callout>{/if}
{#if error}<wa-callout class="top" variant="danger" size="s">{error.message}</wa-callout>{/if}

<div class="layout">
  <div class="library">
    {#each shown as s (s.id)}
      {@const may = s.tools.filter(usable)}
      {@const added = s.tools.filter(isNew).length}
      {@const changed = s.tools.filter(isChanged).length}
      <section class="panel">
        <!-- svelte-ignore a11y_no_static_element_interactions -->
        <div class="head" draggable="true" ondragstart={(e) => drag(e, s)} ondragend={() => (dragged = null)}>
          <span class="grip"><wa-icon name="grip-vertical"></wa-icon></span>
          <div class="about">
            <b>{s.name}</b>
            <span class="quiet">{s.url} · checked <wa-relative-time date={s.checked_at} sync></wa-relative-time></span>
          </div>
          {#if project && s.project_id}<wa-tag size="s">this project</wa-tag>{/if}
          {#if needsSignIn(s)}
            <wa-button size="s" variant="brand" loading={signIn.isPending && signIn.variables === s.id} onclick={() => signIn.mutate(s.id)}>
              <wa-icon slot="start" name="key"></wa-icon> Sign in
            </wa-button>
          {/if}
          <wa-button size="s" appearance="plain" loading={check.isPending && check.variables === s.id} onclick={() => check.mutate(s.id)}>
            <wa-icon name="rotate" label="Check now"></wa-icon>
          </wa-button>
          <wa-dropdown onwa-select={(e: Event) => picked(s, e)}>
            <wa-button slot="trigger" size="s" appearance="plain"><wa-icon name="users" label="Give to"></wa-icon></wa-button>
            {#each targets as to, i (`${to.persona}/${to.project_id}`)}
              <wa-dropdown-item value={String(i)}>{to.icon} {to.name}</wa-dropdown-item>
            {/each}
          </wa-dropdown>
          <wa-button size="s" appearance="plain" onclick={() => (editing = s.id)}><wa-icon name="pen" label="Edit"></wa-icon></wa-button>
          {#if s.project_id}
            <wa-button size="s" appearance="plain" title="Every project sees it then" onclick={() => act.mutate(() => api.shareMCP(s.id))}>
              <wa-icon slot="start" name="globe"></wa-icon> Make global
            </wa-button>
          {/if}
          <wa-button size="s" appearance="plain" onclick={() => remove(s)}><wa-icon name="trash" label="Remove"></wa-icon></wa-button>
        </div>
        {#if s.error && !(needsSignIn(s) && !s.has_secret)}
          <wa-callout variant="danger" size="s"><wa-icon slot="icon" name="triangle-exclamation"></wa-icon>The last check failed: {s.error}</wa-callout>
        {/if}
        {#if s.tools.length}
          <div class="tools">
            <span class="names" title={may.map((t) => t.name).join(', ')}>
              {#if may.length}<b>{may.length} of {s.tools.length} tools allowed</b> <span class="quiet">{may.map((t) => t.name).join(', ')}</span>
              {:else}<b>No tool allowed yet</b> <span class="quiet">agents do not get this server until you allow some</span>{/if}
            </span>
            {#if changed}<wa-badge variant="warning" pill>{changed} changed</wa-badge>{/if}
            {#if added && may.length}<wa-badge variant="warning" pill>{added} new</wa-badge>{/if}
            <wa-button size="s" variant={may.length && !changed ? 'neutral' : 'brand'} onclick={() => (choosing = s.id)}>Choose tools</wa-button>
          </div>
        {:else if !s.error}
          <p class="quiet">The server has no tools.</p>
        {/if}
      </section>
    {:else}
      {#if registry.data}
        <section class="panel quiet">{search ? 'Nothing matches.' : 'No MCP servers yet. Add one from the public registry, or by its URL.'}</section>
      {/if}
    {/each}
  </div>

  <Targets {targets} {project} {gifts} icon="plug" hint="Drop MCP servers here" dragging={!!dragged} ondrop={drop}
    onchoose={(g) => (part = g.id)} onremove={(g) => act.mutate(() => api.unassignMCP(g.id))} />
</div>

{#if adding}<ServerDialog {project} onadded={added} onclose={() => (adding = false)} />{/if}
{#if editingServer}<ServerDialog server={editingServer} {project} onclose={() => (editing = 0)} />{/if}
{#if partOf && partServer}<PartDialog assignment={partOf} server={partServer} name={partName} onclose={() => (part = 0)} />{/if}
{#if choosingServer}<ToolsDialog server={choosingServer} onclose={() => (choosing = 0)} />{/if}

<style>
  .layout {
    display: grid;
    grid-template-columns: minmax(0, 3fr) minmax(0, 2fr);
    gap: var(--wa-space-m);
    align-items: start;
  }
  .library {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-m);
  }
  .head,
  .tools {
    display: flex;
    align-items: center;
    gap: var(--wa-space-xs);
  }
  .head {
    cursor: grab;
  }
  .grip {
    color: var(--wa-color-text-quiet);
  }
  .about {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-width: 0;
  }
  .about .quiet,
  .tools {
    font-size: var(--wa-font-size-s);
  }
  .about .quiet,
  .names {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .tools {
    margin-top: var(--wa-space-xs);
  }
  .names {
    flex: 1;
  }
  p {
    margin: 0;
  }
  .top {
    margin-bottom: var(--wa-space-m);
  }
  @media (max-width: 900px) {
    .layout {
      grid-template-columns: minmax(0, 1fr);
    }
  }
  /* A phone: things are given by their menu, and a server's buttons go
     under its name. */
  @media (max-width: 700px) {
    .grip {
      display: none;
    }
    .head,
    .tools {
      flex-wrap: wrap;
    }
    .about,
    .names {
      flex-basis: 100%;
    }
  }
</style>
