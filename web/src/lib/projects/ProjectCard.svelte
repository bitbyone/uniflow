<script lang="ts">
  // A project or a room on its card: how it stands, what goes on in it or
  // went on last, who is on it and how much it did.
  import { createQuery } from '@tanstack/svelte-query'
  import { money, stateLabel, stateTone, type Tone } from '#lib/format.ts'
  import Team from '#lib/persona/Team.svelte'
  import { envStatus, members } from '#lib/project.ts'
  import { q } from '#lib/queries.ts'
  import Channel from '#lib/slack/Channel.svelte'
  import type { Project } from '#lib/types.ts'
  import Avatar from '#lib/ui/Avatar.svelte'
  import Card from '#lib/ui/Card.svelte'
  import Slide from '#lib/ui/Slide.svelte'
  import State from '#lib/ui/State.svelte'
  import Activity from './Activity.svelte'

  let { project: p }: { project: Project } = $props()

  const personas = createQuery(() => q.personas())
  const workers = createQuery(() => q.workers())
  const overview = createQuery(() => q.projectOverview(p.id))
  const o = $derived(overview.data)
  const env = $derived(envStatus(workers.data ?? [], p.env))
  const repos = $derived(p.repos ?? [])
  const waiting = $derived(o?.threads.WAITING_HUMAN ?? 0)
  const working = $derived((o?.threads.RUNNING ?? 0) + (o?.threads.QUEUED ?? 0))
  const now = $derived(o?.now[0])
  const who = $derived(personas.data?.find((x) => x.name === now?.persona))

  // What it needs comes before what it does.
  const stands = $derived.by((): { tone: Tone; label: string } | undefined => {
    if (workers.isSuccess && !env.ok) return { tone: 'failed', label: 'Env not ready' }
    if (waiting) return { tone: 'waiting', label: waiting === 1 ? '1 waits for you' : `${waiting} wait for you` }
    if (working) return { tone: 'active', label: `${working} at work` }
  })
  const icons: Partial<Record<Tone, string>> = { done: 'circle-check', failed: 'triangle-exclamation' }
</script>

<Card href="/projects/{p.id}">
  {#snippet head()}
    <span class="tile"><wa-icon name={p.room ? 'comments' : 'folder'}></wa-icon></span>
    <div class="grow">
      <div class="top">
        <h2 class="grow"><a href="/projects/{p.id}"><Slide text={p.name} /></a></h2>
        {#if stands}<State {...stands} />{:else if o}<span class="quiet tiny">Idle</span>{/if}
      </div>
      <div class="where quiet tiny">
        <Channel id={p.slack_channel} />
        {#if repos.length}
          <span class="repo"><wa-icon name="code-branch"></wa-icon><span class="cut">{repos.length === 1 ? repos[0]!.url.replace(/\.git$/, '').split('/').pop() : `${repos.length} repos`}</span></span>
        {/if}
      </div>
    </div>
  {/snippet}

  <div class="line small">
    {#if workers.isSuccess && !env.ok}
      <wa-icon name="triangle-exclamation" class="bad"></wa-icon>
      <a class="grow cut" href={env.workers.length ? '/workers' : `/projects/${p.id}/settings`}>{p.env} is {env.text}</a>
    {:else if now}
      <Avatar small icon={who?.icon} face={who?.face} title={who?.display_name ?? now.persona} />
      <a class="grow cut" href="/threads/{now.thread_id}" title={now.text}>{now.question ? '' : `${who?.display_name ?? now.persona}: `}{now.text}</a>
      <span class="quiet tiny"><wa-relative-time date={now.since} sync></wa-relative-time></span>
    {:else if o?.latest}
      {@const tone = stateTone(o.latest.state)}
      <wa-icon name={icons[tone] ?? 'hourglass-half'} class={tone === 'done' ? 'ok' : tone === 'failed' ? 'bad' : 'quiet'} label={stateLabel(o.latest.state)}></wa-icon>
      <a class="grow cut" href="/threads/{o.latest.id}" title={o.latest.title}>{o.latest.title}</a>
      <span class="quiet tiny"><wa-relative-time date={o.latest.updated_at} sync></wa-relative-time></span>
    {:else if o}
      <span class="quiet">{p.room ? 'Nothing asked yet' : 'No threads yet'}</span>
    {/if}
  </div>

  <footer>
    <Team team={members(p, personas.data ?? [])} />
    {#if o}
      <span class="week quiet tiny num cut">
        {#if o.week.threads}
          <span class:count={o.week.cost > 0}>{o.week.threads} {o.week.threads === 1 ? 'thread' : 'threads'}{o.week.cost ? ' · ' : ''}</span>{o.week.cost ? money(o.week.cost, o.week.currency) : ''} this week
        {:else}Quiet this week{/if}
      </span>
      <Activity days={o.days} />
    {/if}
  </footer>
</Card>

<style>
  .tile {
    display: grid;
    flex: none;
    place-items: center;
    width: 40px;
    height: 40px;
    border-radius: var(--uf-radius-control);
    background: var(--uf-active-fill);
    color: var(--uf-active-text);
  }
  .top {
    display: flex;
    align-items: center;
    gap: var(--wa-space-2xs);
    /* As tall with a state as without. */
    height: 21px;
  }
  .where {
    display: flex;
    align-items: center;
    gap: var(--wa-space-s);
    min-width: 0;
    margin-top: var(--wa-space-xs);
  }
  .repo {
    display: flex;
    align-items: center;
    gap: var(--wa-space-2xs);
    min-width: 0;
  }
  .where wa-icon {
    flex: none;
  }
  .line {
    display: flex;
    align-items: center;
    gap: var(--uf-space-sm);
    min-height: 21px;
  }
  .line > wa-icon {
    flex: none;
    width: var(--uf-avatar-s);
  }
  .line a {
    color: var(--wa-color-text-normal);
  }
  footer {
    display: flex;
    align-items: center;
    gap: var(--wa-space-s);
    min-height: 34px;
    margin-top: var(--wa-space-s);
    padding-top: var(--wa-space-s);
    border-top: 1px solid var(--uf-line);
  }
  .week {
    margin-inline-start: auto;
  }
  @media (max-width: 700px) {
    /* The bars have the threads. */
    .count {
      display: none;
    }
  }
</style>
