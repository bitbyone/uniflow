<script lang="ts">
  // A project's overview: what waits for the person, how its work goes,
  // what it cost, who works on it and whether it is set up.
  import { createQuery } from '@tanstack/svelte-query'
  import { money, tokens } from '#lib/format.ts'
  import { unoffered, offered } from '#lib/offers.ts'
  import { envStatus, members, notSignedIn } from '#lib/project.ts'
  import { q } from '#lib/queries.ts'

  import Channel from '#lib/slack/Channel.svelte'
  import Avatar from '#lib/ui/Avatar.svelte'
  import Card from '#lib/ui/Card.svelte'
  import Empty from '#lib/ui/Empty.svelte'
  import Stat from '#lib/ui/Stat.svelte'
  import Stats from '#lib/ui/Stats.svelte'
  import ThreadTable from '#lib/ui/ThreadTable.svelte'

  let { data } = $props()

  const projects = createQuery(() => q.projects())
  const personas = createQuery(() => q.personas())
  const workers = createQuery(() => q.workers())
  const threads = createQuery(() => q.projectThreads(data.id))
  const overview = createQuery(() => q.projectOverview(data.id))

  const project = $derived(projects.data?.find((p) => p.id === data.id))
  const o = $derived(overview.data)
  const team = $derived(project ? members(project, personas.data ?? []) : [])
  const waiting = $derived((threads.data ?? []).filter((t) => t.state === 'WAITING_HUMAN'))
  const recent = $derived((threads.data ?? []).slice(0, 8))
  const spentBy = (name: string) => o?.by_persona.find((p) => p.persona === name)
  const count = (...states: (keyof NonNullable<typeof o>['threads'])[]) => states.reduce((n, s) => n + (o?.threads[s] ?? 0), 0)

  // What the project needs before its threads can run, each with where to
  // fix it.
  const setup = $derived.by(() => {
    if (!project) return []
    const env = envStatus(workers.data ?? [], project.env)
    const offers = offered(workers.data ?? [])
    const out = notSignedIn(workers.data ?? [], project.env)
    const unreachable = team.flatMap((m) => {
      if (!m.persona) return [`${m.name} is no persona`]
      const problems = unoffered(m.persona, offers).map((p) => `${m.persona!.display_name}: ${p}`)
      const why = out.get(m.persona.agent)
      if (why) problems.push(`${m.persona.display_name}: ${why}`)
      return problems
    })
    return [
      { ok: env.ok, text: `Env ${project.env} ${env.text}`, fix: env.workers.length ? '/workers' : `/projects/${data.id}/settings` },
      { ok: !!project.slack_channel, channel: project.slack_channel, text: project.slack_channel ? 'Slack channel' : 'No Slack channel: threads start from the web UI only', fix: `/projects/${data.id}/settings` },
      ...(project.room ? [] : [{ ok: (project.repos ?? []).length > 0, text: `${(project.repos ?? []).length} ${project.repos?.length === 1 ? 'repository' : 'repositories'}`, fix: `/projects/${data.id}/settings` }]),
      { ok: unreachable.length === 0, text: unreachable.length ? unreachable.join('; ') : `${team.length} personas, all on a worker and signed in`,
        fix: unreachable.some((u) => u.includes('signed in')) ? '/workers' : `/projects/${data.id}/team` },
    ]
  })
</script>

{#if project}
  {#if waiting.length}
    <wa-callout variant="warning">
      <wa-icon slot="icon" name="hourglass-half"></wa-icon>
      <b>{waiting.length === 1 ? 'A thread waits' : `${waiting.length} threads wait`} for you</b>
      {#each waiting as t (t.id)}<div><a href="/threads/{t.id}">#{t.id} {t.title}</a>{#if t.lead} <span class="quiet">· {t.lead}</span>{/if}</div>{/each}
    </wa-callout>
  {/if}

  <Stats>
    <Stat icon="bolt" tone="active" label="At work" value={count('RUNNING', 'QUEUED')} note="{o?.active_runs ?? 0} runs active" />
    <Stat icon="comment-dots" tone="waiting" label="Waiting for you" value={count('WAITING_HUMAN')} note="open questions" />
    <Stat icon="circle-check" tone="done" label="Done" value={count('DONE')} note="{count('FAILED')} failed" />
    <Stat icon="coins" tone="idle" label="This week" value={money(o?.week.cost ?? 0, o?.week.currency)}
      note="{o?.week.threads ?? 0} threads · {tokens((o?.week.input_tokens ?? 0) + (o?.week.output_tokens ?? 0))} tokens" />
  </Stats>

  <div class="two">
    <div class="stack">
      <Card title="Recent threads" flush>
        {#snippet actions()}<a href="/projects/{data.id}/threads">View all</a>{/snippet}
        {#if recent.length}
          <ThreadTable threads={recent} short />
        {:else}
          <Empty icon="message">{project.room ? 'Nothing asked yet. Mention @uniflow in its Slack channel, or start here.' : 'No threads yet. Start one, or write in its Slack channel.'}</Empty>
        {/if}
      </Card>

      {#if !project.room}<Card title="Repositories" flush>
        {#snippet actions()}{#if o?.last_activity}<span class="quiet tiny">last activity <wa-relative-time date={o.last_activity} sync></wa-relative-time></span>{/if}{/snippet}
        <ul class="list">
          {#each project.repos ?? [] as r (r.url)}
            <li>
              <wa-icon name="code-branch" class="quiet"></wa-icon>
              <a href={r.url.replace(/\.git$/, '')} target="_blank" rel="noreferrer" class="name grow cut">{r.url.replace(/^https:\/\/(www\.)?github\.com\//, '').replace(/\.git$/, '')}</a>
              <span class="quiet small">{r.base_branch || 'default branch'}</span>
            </li>
          {:else}
            <li class="quiet">None: its agents start with what is asked only.</li>
          {/each}
        </ul>
      </Card>{/if}
    </div>

    <div class="stack">
      <Card title={project.room ? 'Agents' : 'Team'} flush>
        {#snippet actions()}<a href="/projects/{data.id}/team">Manage</a>{/snippet}
        <ul class="list">
          {#each team as m (m.name)}
            {@const spent = spentBy(m.name)}
            <li>
              <Avatar icon={m.persona?.icon} face={m.persona?.face} />
              <span class="grow"><a class="name" href="/projects/{data.id}/team/{m.name}">{m.persona?.display_name ?? m.name}</a>{#if m.lead} <span class="tag brand">Lead</span>{/if}
                <small>{m.persona?.agent ?? '?'}{m.persona?.model ? ` · ${m.persona.model}` : ''}</small></span>
              <span class="quiet small num">{spent ? `${spent.runs} ${spent.runs === 1 ? 'run' : 'runs'} · ${money(spent.cost, spent.currency)}` : 'no runs'}</span>
            </li>
          {/each}
        </ul>
      </Card>

      <Card title="Setup" flush>
        {#snippet actions()}<a href="/projects/{data.id}/settings">Settings</a>{/snippet}
        <ul class="list">
          {#each setup as s (s.text)}
            <li>
              <wa-icon name={s.ok ? 'circle-check' : 'triangle-exclamation'} class={s.ok ? 'ok' : 'warn'} label={s.ok ? 'Ready' : 'Needs you'}></wa-icon>
              <span class="grow anywhere">{s.text}{#if 'channel' in s && s.channel}{' '}<Channel id={s.channel} />{/if}</span>
              {#if !s.ok}<a href={s.fix}>Fix</a>{/if}
            </li>
          {/each}
        </ul>
      </Card>

      <p class="quiet tiny">All told {money(o?.total.cost ?? 0, o?.total.currency)} for {o?.total.threads ?? 0} threads in {o?.runs ?? 0} runs. Cost is as the agents
        report it: an API's price even for a subscription, and none for an agent that says none.</p>
    </div>
  </div>
{/if}
