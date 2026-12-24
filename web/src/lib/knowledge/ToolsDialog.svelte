<script lang="ts">
  // Which tools of an MCP server agents may use.
  import { untrack } from 'svelte'
  import { createMutation } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { checked, onClosed, value } from '#lib/dom.ts'
  import { isChanged, isNew, usable } from '#lib/mcp.ts'
  import type { MCPServer, MCPTool } from '#lib/types.ts'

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

<wa-dialog label="Tools of {server.name}" {open} onwa-after-hide={onClosed(onclose)} style="--width: 48rem">
  <p class="quiet">Agents use the tools you tick without asking you again, those that change things too. All others are refused.</p>
  <div class="row bar">
    <wa-input size="s" placeholder="Search" with-clear value={search} oninput={(e: Event) => (search = value(e))}></wa-input>
    <span class="grow"></span>
    <wa-button size="s" onclick={() => tick((t) => t.read_only)}>Read-only</wa-button>
    <wa-button size="s" onclick={() => tick(() => true)}>All</wa-button>
    <wa-button size="s" onclick={() => tick(() => false)}>None</wa-button>
  </div>
  <div class="tools">
    {#each shown as t (t.name)}
      <div class="tool">
        <wa-checkbox size="s" checked={allowed[t.name]} onchange={(e: Event) => (allowed[t.name] = checked(e))}><b>{t.name}</b></wa-checkbox>
        {#if waits(t)}<wa-badge variant="warning" pill>{isNew(t) ? 'new' : 'changed'}</wa-badge>{/if}
        {#if t.read_only}<wa-tag size="s">read-only</wa-tag>{/if}
        <div class="quiet about">{t.description || t.title}</div>
        {#if isChanged(t)}
          <div class="quiet about">{t.was === t.description ? 'What it takes has changed since you allowed it.' : `You allowed: ${t.was}`}</div>
        {/if}
      </div>
    {:else}
      <p class="quiet">Nothing matches.</p>
    {/each}
  </div>
  {#if save.error}<wa-callout variant="danger" size="s">{save.error.message}</wa-callout>{/if}
  <div slot="footer" class="row">
    <span class="quiet grow">{count} of {tools.length} ticked</span>
    <wa-button onclick={() => (open = false)}>Cancel</wa-button>
    <wa-button variant="brand" loading={save.isPending} onclick={() => save.mutate()}>Save</wa-button>
  </div>
</wa-dialog>

<style>
  p {
    margin-top: 0;
  }
  .row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-xs);
    width: 100%;
  }
  .grow {
    flex: 1;
  }
  .tools {
    margin-top: var(--wa-space-xs);
  }
  .tool {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-2xs) var(--wa-space-xs);
    padding: var(--wa-space-xs) 0;
    border-top: 1px solid var(--wa-color-surface-border);
  }
  .about {
    flex-basis: 100%;
    max-height: 8rem;
    overflow-y: auto;
    padding-left: 1.6rem;
    font-size: var(--wa-font-size-s);
    white-space: pre-line;
    overflow-wrap: anywhere;
  }
</style>
