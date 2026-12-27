<script lang="ts" module>
  import type { KnowledgeKind } from '#lib/types.ts'

  // What is open: a skill or a document (id 0 is a new one), a folder,
  // skills from git, or an MCP server and its tools. An update is of a
  // source, waiting to be taken.
  export type Shown =
    | { is: 'item'; id: number; kind: KnowledgeKind }
    | { is: 'folder' | 'server'; id: number }
    | { is: 'tools' | 'update'; id: number }
    | { is: 'skills' }
</script>

<script lang="ts">
  // The dialog of a skill, a document, their sources, or an MCP server.
  import { createQuery } from '@tanstack/svelte-query'
  import { needsSignIn } from '#lib/mcp.ts'
  import { q } from '#lib/queries.ts'
  import FolderDialog from './FolderDialog.svelte'
  import ItemDialog from './ItemDialog.svelte'
  import ServerDialog from './ServerDialog.svelte'
  import SourceDialog from './SourceDialog.svelte'
  import ToolsDialog from './ToolsDialog.svelte'
  import UpdateDialog from './UpdateDialog.svelte'

  let { shown = $bindable(), project }: { shown: Shown | null; project: number } = $props()

  const registry = createQuery(() => q.knowledge())
  const servers = createQuery(() => q.mcp())
  const source = (id: number) => registry.data?.sources?.find((s) => s.id === id)
  const server = (id: number) => servers.data?.servers?.find((s) => s.id === id)

  // One may have opened the next before it was gone itself.
  const closes = (at: Shown) => () => {
    if (shown === at) shown = null
  }
</script>

{#if shown}
  {#key shown}
    {@const at = shown}
    {@const onclose = closes(at)}
    {#if at.is === 'item'}
      <ItemDialog id={at.id} kind={at.kind} {project} {onclose} />
    {:else if at.is === 'folder'}
      <FolderDialog source={source(at.id)} {project} {onclose} />
    {:else if at.is === 'skills'}
      <SourceDialog {project} {onclose} />
    {:else if at.is === 'server'}
      <ServerDialog server={server(at.id)} {project} onadded={(s) => { if (!needsSignIn(s)) shown = { is: 'tools', id: s.id } }} {onclose} />
    {:else if at.is === 'tools'}
      {@const s = server(at.id)}
      {#if s}<ToolsDialog server={s} {onclose} />{/if}
    {:else if at.is === 'update'}
      {@const s = source(at.id)}
      {#if s}<UpdateDialog source={s} {onclose} />{/if}
    {/if}
  {/key}
{/if}
