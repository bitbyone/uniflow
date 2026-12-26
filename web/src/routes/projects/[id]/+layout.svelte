<script lang="ts">
  // A project's space, or a room's, with fewer pages: its name and how it stands, and its own pages. Its
  // tasks are a page of their own in the sidebar.
  import { page } from '$app/state'
  import { createQuery } from '@tanstack/svelte-query'
  import { envStatus, slackLink } from '#lib/project.ts'
  import { q } from '#lib/queries.ts'
  import Channel from '#lib/slack/Channel.svelte'
  import Card from '#lib/ui/Card.svelte'
  import NewTask from '#lib/ui/NewTask.svelte'
  import Page from '#lib/ui/Page.svelte'
  import State from '#lib/ui/State.svelte'

  let { data, children } = $props()

  const projects = createQuery(() => q.projects())
  const workers = createQuery(() => q.workers())
  const project = $derived(projects.data?.find((p) => p.id === data.id))
  const env = $derived(project ? envStatus(workers.data ?? [], project.env) : undefined)
  const slack = $derived(slackLink(project?.slack_channel ?? ''))

  const base = $derived(`/projects/${data.id}`)
  const tabs = $derived(project?.room ? [
    { href: base, label: 'Overview' },
    { href: `${base}/team`, label: 'Agents' },
    { href: `${base}/everyone`, label: 'For the room' },
    { href: `${base}/blocks`, label: 'Blocks' },
    { href: `${base}/settings`, label: 'Settings' },
  ] : [
    { href: base, label: 'Overview' },
    { href: `${base}/team`, label: 'Team' },
    { href: `${base}/everyone`, label: 'For the team' },
    { href: `${base}/blocks`, label: 'Blocks' },
    { href: `${base}/flows`, label: 'Flows' },
    { href: `${base}/settings`, label: 'Settings' },
  ])
</script>

{#if !project}
  {#if projects.isSuccess}
    <Page title="No such project"><Card>There is no project {data.id}. <a href="/projects">All projects</a></Card></Page>
  {/if}
{:else if page.route.id === '/projects/[id]/tasks'}
  {@render children()}
{:else}
  <Page title={project.name} crumbs={project.room ? [{ label: 'Company', href: '/company' }, { label: 'Rooms', href: '/company/rooms' }] : [{ label: 'Projects', href: '/projects' }]} {tabs}>
    {#snippet subtitle()}
      {#if env}<span>{project.env} {env.text}</span><State tone={env.ok ? 'done' : 'waiting'} label={env.ok ? 'Ready' : 'Not ready'} />{/if}
      <Channel id={project.slack_channel} none="no Slack channel" />
    {/snippet}
    {#snippet actions()}
      {#if slack}<wa-button href={slack} target="_blank"><wa-icon slot="start" name="slack"></wa-icon> Open in Slack</wa-button>{/if}
      <NewTask project={project.id} />
    {/snippet}
    {@render children()}
  </Page>
{/if}
