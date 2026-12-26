<script lang="ts">
  // One persona of the team in the project: all it is told and given, the
  // company's, its own and the project's, and what it gets only here.
  import { createQuery } from '@tanstack/svelte-query'
  import Editor from '#lib/blocks/Editor.svelte'
  import { emoji } from '#lib/format.ts'
  import { members } from '#lib/project.ts'
  import { q } from '#lib/queries.ts'
  import Tabs from '#lib/ui/Tabs.svelte'

  let { data } = $props()

  const projects = createQuery(() => q.projects())
  const personas = createQuery(() => q.personas())
  const project = $derived(projects.data?.find((p) => p.id === data.id))
  const team = $derived(project ? members(project, personas.data ?? []) : [])
</script>

<Tabs tabs={team.map((m) => ({ label: `${emoji(m.persona?.icon ?? '')} ${m.persona?.display_name ?? m.name}`, href: `/projects/${data.id}/team/${encodeURIComponent(m.name)}` }))} />
{#key `${data.id}/${data.name}`}<Editor project={data.id} persona={data.name} />{/key}
