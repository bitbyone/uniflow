<script lang="ts">
  // Which tools of an MCP server agents may use.
  import { untrack } from 'svelte'
  import { createMutation } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { value } from '#lib/dom.ts'
  import { isChanged, isNew, usable } from '#lib/mcp.ts'
  import Dialog from '#lib/ui/Dialog.svelte'
  import type { MCPServer, MCPTool } from '#lib/types.ts'
  import ToolRow from './ToolRow.svelte'

  let { server, onclose }: { server: MCPServer; onclose: () => void } = $props()

  let open = $state(true)
  // As they are when the dialog opens: what the person allows is what they
  // saw, whatever the server changes meanwhile.
  const tools = untrack(() => server.tools)
  const first = !tools.some((t) => t.decided)
  let allowed = $state<Record<string, boolean>>(Object.fromEntries(tools.map((t) => [t.name, usable(t)])))
  let search = $state('')
  const shown = $derived(tools.filter((t) => `${t.name} ${t.title} ${t.description}`.toLowerCase().includes(search.trim().toLowerCase()))
    .sort((a, b) => Number(waits(b)) - Number(waits(a))))
  const count = $derived(tools.filter((t) => allowed[t.name]).length)
  const waits = (t: MCPTool) => !first && (isNew(t) || isChanged(t))
  const tick = (f: (t: MCPTool) => boolean) => {
    for (const t of shown) allowed[t.name] = f(t)
  }

  const save = createMutation(() => ({
    mutationFn: () => api.allowMCP(server.id, Object.fromEntries(tools.filter((t) => allowed[t.name]).map((t) => [t.name, t.hash]))),
    onSuccess: () => (open = false),
  }))
</script>

<Dialog title="Tools of {server.name}" size="l" bind:open {onclose} onsubmit={() => save.mutate()} busy={save.isPending} error={save.error}
  note="{count} of {tools.length} ticked">
  <p class="quiet">Agents use the tools you tick without asking you again, those that change things too. All others are refused.</p>
  <div class="row tight">
    <wa-input data-live class="grow" placeholder="Search" with-clear value={search} oninput={(e: Event) => (search = value(e))}>
      <wa-icon slot="start" name="magnifying-glass"></wa-icon>
    </wa-input>
    <wa-button onclick={() => tick((t) => t.read_only)}>Read-only</wa-button>
    <wa-button onclick={() => tick(() => true)}>All</wa-button>
    <wa-button onclick={() => tick(() => false)}>None</wa-button>
  </div>
  <ul class="plain">
    {#each shown as t (t.name)}
      <ToolRow tool={t} on={allowed[t.name]} onchange={(on) => (allowed[t.name] = on)} waits={waits(t) ? (isNew(t) ? 'new' : 'changed') : ''}>
        {#if isChanged(t)}<p>{t.was === t.description ? 'What it takes has changed since you allowed it.' : `You allowed: ${t.was}`}</p>{/if}
      </ToolRow>
    {:else}
      <li class="quiet">Nothing matches.</li>
    {/each}
  </ul>
</Dialog>
