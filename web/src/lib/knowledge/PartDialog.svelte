<script lang="ts">
  // Which of the allowed tools of an MCP server a persona or a team has.
  import { untrack } from 'svelte'
  import { createMutation } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { checked, onClosed, value } from '#lib/dom.ts'
  import { usable } from '#lib/mcp.ts'
  import type { MCPAssignment, MCPServer } from '#lib/types.ts'

  let { assignment, server, name, onclose }: { assignment: MCPAssignment; server: MCPServer; name: string; onclose: () => void } = $props()

  let open = $state(true)
  const was = untrack(() => assignment)
  // One chosen before that waits for the person again stays chosen.
  const tools = untrack(() => server.tools.filter((t) => usable(t) || was.tools?.includes(t.name)))
  let some = $state(was.tools !== null)
  let chosen = $state<Record<string, boolean>>(Object.fromEntries(tools.map((t) => [t.name, was.tools?.includes(t.name) ?? false])))
  const names = $derived(tools.filter((t) => chosen[t.name]).map((t) => t.name))

  const save = createMutation(() => ({
    mutationFn: () => api.assignMCP({ server_id: was.server_id, persona: was.persona, project_id: was.project_id, tools: some ? names : null }),
    onSuccess: () => (open = false),
  }))
</script>

<wa-dialog label="{server.name} for {name}" {open} onwa-after-hide={onClosed(onclose)} style="--width: 42rem">
  <wa-select label="Tools" value={some ? 'some' : 'all'} onchange={(e: Event) => (some = value(e) === 'some')}
    hint={some ? 'A tool you allow on the server later is not among them until you tick it here.' : 'Those you allow on the server later too.'}>
    <wa-option value="all">All allowed on the server</wa-option>
    <wa-option value="some">Only some</wa-option>
  </wa-select>
  {#if some}
    <div class="tools">
      {#each tools as t (t.name)}
        <div class="tool">
          <wa-checkbox size="s" checked={chosen[t.name]} onchange={(e: Event) => (chosen[t.name] = checked(e))}><b>{t.name}</b></wa-checkbox>
          {#if t.read_only}<wa-tag size="s">read-only</wa-tag>{/if}
          {#if !usable(t)}<wa-badge variant="warning" pill>not allowed on the server now</wa-badge>{/if}
          <div class="quiet about">{t.description || t.title}</div>
        </div>
      {:else}
        <p class="quiet">No tool is allowed on the server yet: allow some there first.</p>
      {/each}
    </div>
  {/if}
  {#if save.error}<wa-callout variant="danger" size="s">{save.error.message}</wa-callout>{/if}
  <div slot="footer" class="row">
    <span class="quiet grow">{some ? `${names.length} of ${tools.length} ticked` : ''}</span>
    <wa-button onclick={() => (open = false)}>Cancel</wa-button>
    <wa-button variant="brand" loading={save.isPending} disabled={some && !names.length} onclick={() => save.mutate()}>Save</wa-button>
  </div>
</wa-dialog>

<style>
  .row {
    display: flex;
    align-items: center;
    gap: var(--wa-space-xs);
    width: 100%;
  }
  .grow {
    flex: 1;
  }
  .tools {
    margin-top: var(--wa-space-s);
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
    max-height: 4.5rem;
    overflow-y: auto;
    padding-left: 1.6rem;
    font-size: var(--wa-font-size-s);
    white-space: pre-line;
    overflow-wrap: anywhere;
  }
</style>
