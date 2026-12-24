<script lang="ts">
  // The skills, documents and MCP servers a project sees, its own and everyone's, given
  // to its team or to a persona of it.
  import { createQuery } from '@tanstack/svelte-query'
  import { emoji } from '#lib/format.ts'
  import type { Target } from '#lib/knowledge.ts'
  import Registry from '#lib/knowledge/Registry.svelte'
  import { q } from '#lib/queries.ts'

  let { data } = $props()

  const projects = createQuery(() => q.projects())
  const personas = createQuery(() => q.personas())
  const registry = createQuery(() => q.knowledge())
  const servers = createQuery(() => q.mcp())
  const project = $derived(projects.data?.find((p) => p.id === data.id))
  // One that left the team shows as long as it has something here.
  const names = $derived(project ? [...new Set([project.persona, ...(project.team ?? []),
    ...[...(registry.data?.assignments ?? []), ...(servers.data?.assignments ?? [])].filter((a) => a.project_id === data.id && a.persona).map((a) => a.persona)])] : [])
  const targets = $derived<Target[]>([
    { persona: '', project_id: data.id, name: 'The whole team', icon: '👥' },
    ...names.map((name) => {
      const p = personas.data?.find((p) => p.name === name)
      return { persona: name, project_id: data.id, name: p?.display_name ?? name, icon: emoji(p?.icon ?? '') }
    }),
  ])
</script>

{#key data.id}<Registry project={data.id} {targets} />{/key}
