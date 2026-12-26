<script lang="ts">
  // The MCP servers there are, and which of their tools agents may use.
  // They are given as blocks.
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { goto } from '$app/navigation'
  import { page } from '$app/state'
  import { api } from '#lib/api.ts'
  import { isChanged, isNew, needsSignIn, usable } from '#lib/mcp.ts'
  import { q } from '#lib/queries.ts'
  import type { MCPServer } from '#lib/types.ts'
  import Card from '#lib/ui/Card.svelte'
  import Empty from '#lib/ui/Empty.svelte'
  import ErrorNote from '#lib/ui/ErrorNote.svelte'
  import IconButton from '#lib/ui/IconButton.svelte'
  import State from '#lib/ui/State.svelte'
  import ServerDialog from './ServerDialog.svelte'
  import Thing from './Thing.svelte'
  import ToolsDialog from './ToolsDialog.svelte'

  let { project, search, adding = $bindable() }: { project: number; search: string; adding: boolean } = $props()

  const registry = createQuery(() => q.mcp())
  const servers = $derived((registry.data?.servers ?? []).filter((s) => s.project_id === 0 || s.project_id === project))
  const shown = $derived(servers
    .filter((s) => `${s.name} ${s.url} ${s.tools.map((t) => t.name).join(' ')}`.toLowerCase().includes(search.trim().toLowerCase()))
    .sort((a, b) => b.project_id - a.project_id || a.name.localeCompare(b.name)))
  // A sign-in comes back with the server to go on with, or what went wrong.
  const back = page.url.searchParams
  const refused = back.get('error') ?? ''
  let choosing = $state(Number(back.get('server')) || 0)
  let editing = $state(0)
  if (back.has('kind')) void goto(page.url.pathname, { replaceState: true })
  const choosingServer = $derived(servers.find((s) => s.id === choosing))
  const editingServer = $derived(servers.find((s) => s.id === editing))

  const act = createMutation(() => ({ mutationFn: (f: () => Promise<unknown>) => f() }))
  const check = createMutation(() => ({ mutationFn: (id: number) => api.checkMCP(id) }))
  const signIn = createMutation(() => ({
    mutationFn: (id: number) => api.signInToMCP(id),
    onSuccess: ({ url }) => location.assign(url),
  }))
  const error = $derived(act.error ?? check.error ?? signIn.error ?? registry.error)

  function remove(s: MCPServer) {
    if (confirm(`Remove ${s.name}? Whoever it is given to loses it now.`)) act.mutate(() => api.removeMCP(s.id))
  }
  function added(s: MCPServer) {
    if (!needsSignIn(s)) choosing = s.id
  }
</script>

{#if !signIn.isPending}<ErrorNote error={refused} />{/if}
<ErrorNote {error} />

<div class="stack">
    {#each shown as s (s.id)}
      {@const may = s.tools.filter(usable)}
      {@const added = s.tools.filter(isNew).length}
      {@const changed = s.tools.filter(isChanged).length}
      <Card flush>
        <Thing name={s.name} head>
          {#snippet about()}{s.url} · checked <wa-relative-time date={s.checked_at} sync></wa-relative-time>{/snippet}
          {#if project && s.project_id}<span class="tag">this project</span>{/if}
          {#if needsSignIn(s)}
            <wa-button size="s" variant="brand" loading={signIn.isPending && signIn.variables === s.id} onclick={() => signIn.mutate(s.id)}>
              <wa-icon slot="start" name="key"></wa-icon> Sign in
            </wa-button>
          {/if}
          <IconButton icon="rotate" label="Check now" loading={check.isPending && check.variables === s.id} onclick={() => check.mutate(s.id)} />
          <IconButton icon="pen" label="Edit" onclick={() => (editing = s.id)} />
          {#if s.project_id}<IconButton icon="globe" label="Make global: every project sees it then" onclick={() => act.mutate(() => api.shareMCP(s.id))} />{/if}
          <IconButton icon="trash" label="Remove" onclick={() => remove(s)} />
        </Thing>
        {#if s.error && !(needsSignIn(s) && !s.has_secret)}
          <div class="tools"><ErrorNote error="The last check failed: {s.error}" /></div>
        {/if}
        {#if s.tools.length}
          <div class="tools">
            <span class="grow cut" title={may.map((t) => t.name).join(', ')}>
              {#if may.length}{may.length} of {s.tools.length} tools allowed <span class="quiet">{may.map((t) => t.name).join(', ')}</span>
              {:else}No tool allowed yet <span class="quiet">agents do not get this server until you allow some</span>{/if}
            </span>
            {#if changed}<State tone="waiting" label="{changed} changed" />{/if}
            {#if added && may.length}<State tone="waiting" label="{added} new" />{/if}
            <wa-button size="s" variant={may.length && !changed ? 'neutral' : 'brand'} onclick={() => (choosing = s.id)}>Choose tools</wa-button>
          </div>
        {:else if !s.error}
          <p class="tools quiet">The server has no tools.</p>
        {/if}
      </Card>
    {:else}
      {#if registry.data}
        <Card><Empty icon="plug">{search ? 'Nothing matches.' : 'No MCP servers yet. Add one from the public registry, or by its URL.'}</Empty></Card>
      {/if}
    {/each}
  </div>


{#if adding}<ServerDialog {project} onadded={added} onclose={() => (adding = false)} />{/if}
{#if editingServer}<ServerDialog server={editingServer} {project} onclose={() => (editing = 0)} />{/if}
{#if choosingServer}<ToolsDialog server={choosingServer} onclose={() => (choosing = 0)} />{/if}

<style>
  .tools {
    display: flex;
    align-items: center;
    gap: var(--wa-space-xs);
    padding: 7px var(--uf-card-pad);
    border-top: 1px solid var(--uf-line);
    font-size: var(--wa-font-size-s);
  }
</style>
