<script lang="ts">
  // The threads of a project, or of all of them: by how they stand, by who
  // leads them, by a word.
  import { createQuery } from '@tanstack/svelte-query'
  import type { Tab } from './Tabs.svelte'
  import { value } from '#lib/dom.ts'
  import { q } from '#lib/queries.ts'
  import type { Project, Thread } from '#lib/types.ts'
  import Avatar from './Avatar.svelte'
  import Card from './Card.svelte'
  import Empty from './Empty.svelte'
  import NewThread from './NewThread.svelte'
  import Page from './Page.svelte'
  import ThreadTable from './ThreadTable.svelte'

  let { threads, project }: { threads: Thread[]; project?: Project } = $props()

  const views: [string, string, (t: Thread) => boolean][] = [
    ['all', 'All', () => true],
    ['waiting', 'Needs you', (t) => t.state === 'WAITING_HUMAN'],
    ['active', 'Working', (t) => t.state === 'RUNNING' || t.state === 'QUEUED'],
    ['done', 'Done', (t) => t.state === 'DONE'],
    ['failed', 'Failed', (t) => t.state === 'FAILED'],
  ]
  const personas = createQuery(() => q.personas())
  let view = $state('all')
  let text = $state('')
  let lead = $state('')
  let sort = $state<'updated' | 'created'>('updated')

  const leads = $derived([...new Set(threads.map((t) => t.lead).filter(Boolean))].sort())
  const found = $derived(threads.filter((t) => (!lead || t.lead === lead) && `#${t.id} ${t.title}`.toLowerCase().includes(text.trim().toLowerCase())))
  const tabs = $derived<Tab[]>(views.map(([v, label, is]) => ({ value: v, label, count: found.filter(is).length })))
  const shown = $derived(
    found.filter(views.find(([v]) => v === view)![2]).sort((a, b) => (sort === 'updated' ? b.updated_at.localeCompare(a.updated_at) : b.id - a.id)),
  )
</script>

<Page title="Threads" crumbs={project ? [{ label: project.name, href: `/projects/${project.id}` }] : []}
  subtitle={project ? `What ${project.name} works on` : 'What every project works on'} {tabs} tab={view} ontab={(v) => (view = v)}>
  {#snippet actions()}<NewThread project={project?.id} />{/snippet}

  <div class="row filters">
    <wa-input data-live class="search" size="s" placeholder="Search threads" value={text} oninput={(e: Event) => (text = value(e))}>
      <wa-icon slot="start" name="magnifying-glass"></wa-icon>
    </wa-input>
    {#if leads.length > 1}
      <wa-select size="s" class="pick" value={lead || '-'} onchange={(e: Event) => (lead = value(e) === '-' ? '' : value(e))}>
        <wa-option value="-">Led by anyone</wa-option>
        {#each leads as l (l)}{@const p = personas.data?.find((x) => x.name === l)}<wa-option value={l}><Avatar tiny slot="start" icon={p?.icon} face={p?.face} />Led by {l}</wa-option>{/each}
      </wa-select>
    {/if}
    <span class="grow gap"></span>
    <wa-select size="s" class="pick" value={sort} onchange={(e: Event) => (sort = value(e) as typeof sort)}>
      <wa-option value="updated">Latest first</wa-option>
      <wa-option value="created">Newest first</wa-option>
    </wa-select>
  </div>

  <Card flush>
    {#if shown.length}
      <ThreadTable threads={shown} project={!project} />
    {:else}
      <Empty icon="message">{threads.length ? 'No thread here.' : `No threads yet. Start one, or write in ${project ? 'its' : "a project's"} Slack channel.`}</Empty>
    {/if}
  </Card>
</Page>

<style>
  .filters {
    row-gap: var(--wa-space-s);
  }
  .search {
    width: min(300px, 100%);
  }
  .pick {
    width: 180px;
  }
  @media (max-width: 700px) {
    .filters {
      --uf-control-s: 30px;
    }
    .search {
      width: 100%;
    }
    .pick {
      flex: 1;
      min-width: 10rem;
    }
    .gap {
      display: none;
    }
  }
</style>
