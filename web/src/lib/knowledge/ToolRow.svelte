<script lang="ts">
  // A tool of an MCP server to tick, with what it does.
  import type { Snippet } from 'svelte'
  import { checked } from '#lib/dom.ts'
  import type { MCPTool } from '#lib/types.ts'

  let { tool, on, onchange, waits = '', children }: {
    tool: MCPTool
    on: boolean
    onchange: (on: boolean) => void
    // Why the person should look at it.
    waits?: string
    children?: Snippet
  } = $props()
</script>

<li>
  <div class="row tight">
    <wa-checkbox size="s" checked={on} onchange={(e: Event) => onchange(checked(e))}><b>{tool.name}</b></wa-checkbox>
    {#if waits}<span class="tag waiting">{waits}</span>{/if}
    {#if tool.read_only}<span class="tag">read-only</span>{/if}
  </div>
  <div class="about quiet small anywhere">
    {tool.description || tool.title}
    {@render children?.()}
  </div>
</li>

<style>
  li {
    padding: var(--wa-space-xs) 0;
    border-top: 1px solid var(--uf-line);
  }
  .about {
    max-height: 8rem;
    overflow-y: auto;
    padding-inline-start: 1.6rem;
    white-space: pre-line;
  }
</style>
