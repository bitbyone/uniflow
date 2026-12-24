<script lang="ts">
  // Which of the allowed tools of an MCP server a persona or a team has.
  import { untrack } from 'svelte'
  import { createMutation } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { value } from '#lib/dom.ts'
  import { usable } from '#lib/mcp.ts'
  import Dialog from '#lib/ui/Dialog.svelte'
  import type { MCPAssignment, MCPServer } from '#lib/types.ts'
  import ToolRow from './ToolRow.svelte'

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

<Dialog title="{server.name} for {name}" bind:open {onclose} onsubmit={() => save.mutate()} busy={save.isPending} error={save.error}
  disabled={some && !names.length} note={some ? `${names.length} of ${tools.length} ticked` : ''}>
  <wa-select label="Tools" value={some ? 'some' : 'all'} onchange={(e: Event) => (some = value(e) === 'some')}
    hint={some ? 'A tool you allow on the server later is not among them until you tick it here.' : 'Those you allow on the server later too.'}>
    <wa-option value="all">All allowed on the server</wa-option>
    <wa-option value="some">Only some</wa-option>
  </wa-select>
  {#if some}
    <ul class="plain">
      {#each tools as t (t.name)}
        <ToolRow tool={t} on={chosen[t.name]} onchange={(on) => (chosen[t.name] = on)} waits={usable(t) ? '' : 'not allowed on the server now'} />
      {:else}
        <li class="quiet">No tool is allowed on the server yet: allow some there first.</li>
      {/each}
    </ul>
  {/if}
</Dialog>
