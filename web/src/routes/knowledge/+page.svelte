<script lang="ts">
  // The skills, documents and MCP servers every project sees, given to personas wherever
  // they work or to a project's team.
  import { createQuery } from '@tanstack/svelte-query'
  import { emoji } from '#lib/format.ts'
  import type { Target } from '#lib/knowledge.ts'
  import Registry from '#lib/knowledge/Registry.svelte'
  import Page from '#lib/ui/Page.svelte'
  import { q } from '#lib/queries.ts'

  const personas = createQuery(() => q.personas())
  const projects = createQuery(() => q.projects())
  const targets = $derived<Target[]>([
    ...(personas.data ?? []).map((p) => ({ persona: p.name, project_id: 0, name: p.display_name, icon: emoji(p.icon) })),
    ...(projects.data ?? []).map((p) => ({ persona: '', project_id: p.id, name: `${p.name}, the whole team`, icon: '📁' })),
  ])
</script>

<Page title="Knowledge" subtitle="Skills, documents and MCP servers for every project">
  <Registry {targets} />
</Page>
