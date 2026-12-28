<script lang="ts">
  // Adds an MCP server, from the public registry or by its URL; or changes
  // the name of one and how uniflow signs in to it.
  import { untrack } from 'svelte'
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { value } from '#lib/dom.ts'
  import { headerValue, nameFor } from '#lib/mcp.ts'
  import { q } from '#lib/queries.ts'
  import Dialog from '#lib/ui/Dialog.svelte'
  import type { MCPFound, MCPServer } from '#lib/types.ts'

  let { server, project, onadded, onclose }: {
    server?: MCPServer
    project: number
    onadded?: (s: MCPServer) => void
    onclose: () => void
  } = $props()

  let open = $state(true)
  const was = untrack(() => server)
  let url = $state(was?.url ?? '')
  let name = $state(was?.name ?? '')
  let token = $state('')
  let withToken = $state(was?.auth === 'header')
  let header = $state(was?.header || 'Authorization')
  let prefix = $state('')

  // What is typed first is a search, or the server's URL.
  let what = $state('')
  let query = $state('')
  const isURL = (s: string) => /^https?:\/\/./.test(s)
  $effect(() => {
    const text = what.trim()
    const t = setTimeout(() => (query = isURL(text) || text.length < 2 ? '' : text), 300)
    return () => clearTimeout(t)
  })
  const found = createQuery(() => ({ ...q.mcpFound(query), enabled: query !== '' }))

  const host = (u: string) => (URL.canParse(u) ? new URL(u).host : u)
  function pick(f: MCPFound) {
    url = f.url
    // app.linear/linear is linear; com.example/mcp says more as a whole.
    const last = f.name.split('/').at(-1) ?? ''
    name = nameFor(/^(mcp|server|mcp-server)$/i.test(last) ? f.title : last)
    withToken = f.header !== ''
    header = f.header || 'Authorization'
    prefix = f.prefix
  }
  function typed(text: string) {
    what = text
    if (!isURL(text.trim())) return
    url = text.trim()
    name = nameFor(host(url).replace(/^(mcp|api|www)\./, '').split('.')[0])
  }

  const save = createMutation(() => ({
    mutationFn: async () => {
      const auth = withToken ? 'header' : was?.auth === 'oauth' ? 'oauth' : 'none'
      const s = { project_id: project, name: name.trim(), url, auth, header: withToken ? header.trim() : '', secret: withToken ? headerValue(header, prefix, token) : '' } as const
      if (!was) return api.addMCP(s)
      await api.changeMCP(was.id, s)
    },
    onSuccess: (s) => {
      open = false
      if (s) onadded?.(s)
    },
  }))
  const complete = $derived(!!name.trim() && !!url && (!withToken || !!token.trim() || was?.auth === 'header'))
</script>

<Dialog title={was ? `Edit ${was.name}` : 'Add an MCP server'} bind:open fresh={!was} {onclose} onsubmit={() => save.mutate()} label={was ? 'Save' : 'Add'}
  busy={save.isPending} disabled={!complete} error={save.error ?? found.error}>
  {#if !url}
    <wa-input data-live label="Server" placeholder="linear, or https://mcp.example.com/mcp" value={what} oninput={(e: Event) => typed(value(e))}
      hint="Search the public MCP registry, or paste the server's URL."></wa-input>
    {#if found.isFetching}<wa-spinner></wa-spinner>{/if}
    {#if query && found.data}
      <div class="found">
        {#each found.data as f (f.url)}
          <button type="button" class="line" onclick={() => pick(f)}>
            <span class="anywhere"><b>{f.title}</b> <code>{f.url.replace(/^https:\/\//, '')}</code>
            <span class="quiet small">{f.name}{f.description ? ` · ${f.description}` : ''}</span></span>
          </button>
        {:else}
          <p class="quiet">No remote server matches. If you know its URL, paste it.</p>
        {/each}
      </div>
      <p class="quiet small">Anyone can publish in the registry: look at the address before you trust one.</p>
    {/if}
  {:else}
    <div class="row tight">
      <code class="grow anywhere">{url}</code>
      {#if !was}<wa-button size="s" appearance="plain" onclick={() => { url = ''; what = '' }}>Another</wa-button>{/if}
    </div>
    <div class="fields">
      <wa-input label="Name" required value={name} oninput={(e: Event) => (name = value(e))} hint="Agents know the server by it."></wa-input>
      <wa-select label="Sign-in" value={withToken ? 'token' : 'auto'} onchange={(e: Event) => (withToken = value(e) === 'token')}
        hint={withToken ? 'Kept sealed on the server. Agents never see it.' : 'If the server wants you to sign in, you do it in the browser next.'}>
        <wa-option value="auto">None, or in the browser</wa-option>
        <wa-option value="token">With a token</wa-option>
      </wa-select>
      {#if withToken}
        <wa-input label="Token" type="password" autocomplete="off" password-toggle value={token} oninput={(e: Event) => (token = value(e))}
          placeholder={was?.auth === 'header' ? 'leave empty to keep it' : ''}></wa-input>
        <wa-input label="Header" value={header} oninput={(e: Event) => { header = value(e); prefix = '' }}></wa-input>
      {/if}
    </div>
  {/if}
</Dialog>

<style>
  .found {
    max-height: 22rem;
    overflow-y: auto;
  }
</style>
