<script lang="ts">
  // A project's overview: what waits for the person, how its work goes,
  // what it cost, who works on it and whether it is set up.
  import { createQuery } from '@tanstack/svelte-query'
  import { emoji, money, stateLabel, stateVariant, tokens } from '#lib/format.ts'
  import { unoffered, offered } from '#lib/offers.ts'
  import { envStatus, members, notSignedIn } from '#lib/project.ts'
  import { q } from '#lib/queries.ts'

  let { data } = $props()

  const projects = createQuery(() => q.projects())
  const personas = createQuery(() => q.personas())
  const workers = createQuery(() => q.workers())
  const tasks = createQuery(() => q.projectTasks(data.id))
  const overview = createQuery(() => q.projectOverview(data.id))

  const project = $derived(projects.data?.find((p) => p.id === data.id))
  const o = $derived(overview.data)
  const team = $derived(project ? members(project, personas.data ?? []) : [])
  const waiting = $derived((tasks.data ?? []).filter((t) => t.state === 'WAITING_HUMAN'))
  const recent = $derived((tasks.data ?? []).slice(0, 8))
  const spentBy = (name: string) => o?.by_persona.find((p) => p.persona === name)
  const count = (...states: (keyof NonNullable<typeof o>['tasks'])[]) => states.reduce((n, s) => n + (o?.tasks[s] ?? 0), 0)

  // What the project needs before its tasks can run, each with where to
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
      { ok: !!project.slack_channel, text: project.slack_channel ? `Slack channel ${project.slack_channel}` : 'No Slack channel: tasks start from the web UI only', fix: `/projects/${data.id}/settings` },
      { ok: (project.repos ?? []).length > 0, text: `${(project.repos ?? []).length} repositories`, fix: `/projects/${data.id}/settings` },
      { ok: unreachable.length === 0, text: unreachable.length ? unreachable.join('; ') : `${team.length} personas, all on a worker and signed in`,
        fix: unreachable.some((u) => u.includes('signed in')) ? '/workers' : `/projects/${data.id}/team` },

    ]
  })
</script>

{#if project}
  {#if waiting.length}
    <wa-callout variant="warning" class="waiting">
      <wa-icon slot="icon" name="hourglass-half"></wa-icon>
      <b>{waiting.length === 1 ? 'A task waits' : `${waiting.length} tasks wait`} for you</b>
      <ul>
        {#each waiting as t (t.id)}<li><a href="/tasks/{t.id}">#{t.id} {t.title}</a>{#if t.lead} <span class="quiet">· {t.lead}</span>{/if}</li>{/each}
      </ul>
    </wa-callout>
  {/if}

  <div class="tiles">
    <div class="tile"><span class="label">At work</span><span class="value">{count('RUNNING', 'QUEUED')}</span><span class="quiet">{o?.active_runs ?? 0} runs active</span></div>
    <div class="tile"><span class="label">Waiting for you</span><span class="value">{count('WAITING_HUMAN')}</span><span class="quiet">open questions</span></div>
    <div class="tile"><span class="label">Done</span><span class="value">{count('DONE')}</span><span class="quiet">{count('FAILED')} failed</span></div>
    <div class="tile"><span class="label">This week</span><span class="value">{money(o?.week.cost ?? 0, o?.week.currency)}</span>
      <span class="quiet">{o?.week.tasks ?? 0} tasks · {tokens((o?.week.input_tokens ?? 0) + (o?.week.output_tokens ?? 0))} tokens</span></div>
    <div class="tile"><span class="label">All told</span><span class="value">{money(o?.total.cost ?? 0, o?.total.currency)}</span>
      <span class="quiet">{o?.total.tasks ?? 0} tasks · {o?.runs ?? 0} runs</span></div>
  </div>
  <p class="quiet note">Cost is as the agents report it: an API's price even for a subscription, and none for an agent that says none.</p>

  <div class="grid">
    <section class="panel recent">
      <div class="row"><h2>Recent tasks</h2><span class="grow"></span><a href="/projects/{data.id}/tasks">All tasks</a></div>
      {#if recent.length === 0}
        <p class="quiet">No tasks yet. <a href="/projects/{data.id}/tasks">Start one</a>, or write in its Slack channel.</p>
      {:else}
        <ul class="list">
          {#each recent as t (t.id)}
            <li>
              <wa-badge variant={stateVariant[t.state]} appearance="outlined" pill>{stateLabel(t.state)}</wa-badge>
              <a href="/tasks/{t.id}" class="title">#{t.id} {t.title}</a>
              <span class="quiet meta">{t.lead}{t.status_text && ['RUNNING', 'WAITING_HUMAN'].includes(t.state) ? ` · ${t.status_text}` : ''}
                · <wa-relative-time date={t.updated_at} sync></wa-relative-time></span>
            </li>
          {/each}
        </ul>
      {/if}
    </section>

    <section class="panel">
      <div class="row"><h2>Team</h2><span class="grow"></span><a href="/projects/{data.id}/team">Manage</a></div>
      <ul class="list">
        {#each team as m (m.name)}
          {@const spent = spentBy(m.name)}
          <li class="member">
            <span class="avatar">{emoji(m.persona?.icon ?? '')}</span>
            <span class="who"><b>{m.persona?.display_name ?? m.name}</b>{#if m.lead} <wa-tag size="s" variant="brand">lead</wa-tag>{/if}
              <span class="quiet">{m.persona?.agent ?? '?'}{m.persona?.model ? ` · ${m.persona.model}` : ''}</span></span>
            <span class="quiet num">{spent ? `${spent.runs} runs · ${money(spent.cost, spent.currency)}` : 'no runs'}</span>
          </li>
        {/each}
      </ul>
    </section>

    <section class="panel">
      <div class="row"><h2>Setup</h2><span class="grow"></span><a href="/projects/{data.id}/settings">Settings</a></div>
      <ul class="list">
        {#each setup as s (s.text)}
          <li class="check">
            <wa-icon name={s.ok ? 'circle-check' : 'triangle-exclamation'} class={s.ok ? 'ok' : 'warn'} label={s.ok ? 'Ready' : 'Needs you'}></wa-icon>
            <span>{s.text}</span>
            {#if !s.ok}<a href={s.fix}>Fix</a>{/if}
          </li>
        {/each}
      </ul>
    </section>

    <section class="panel">
      <h2>Repositories</h2>
      <ul class="list">
        {#each project.repos ?? [] as r (r.url)}
          <li><wa-icon name="code-branch"></wa-icon>
            <a href={r.url.replace(/\.git$/, '')} target="_blank" rel="noreferrer" class="url">{r.url.replace(/^https:\/\/(www\.)?github\.com\//, '').replace(/\.git$/, '')}</a>
            <span class="quiet">{r.base_branch || 'default branch'}</span></li>
        {:else}
          <li class="quiet">None: its agents start with an empty task.</li>
        {/each}
      </ul>
      {#if o?.last_activity}<p class="quiet">Last activity <wa-relative-time date={o.last_activity} sync></wa-relative-time></p>{/if}
    </section>
  </div>
{/if}

<style>
  .waiting {
    margin-bottom: var(--wa-space-m);
  }
  .waiting ul {
    margin: var(--wa-space-2xs) 0 0;
    padding-left: var(--wa-space-m);
  }
  .tiles {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(11rem, 100%), 1fr));
    gap: var(--wa-space-s);
  }
  .tile {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-3xs);
    padding: var(--wa-space-s) var(--wa-space-m);
    background: var(--wa-color-surface-default);
    border: 1px solid var(--wa-color-surface-border);
    border-radius: var(--wa-border-radius-l);
  }
  .tile .label {
    font-size: var(--wa-font-size-s);
    color: var(--wa-color-text-quiet);
  }
  .tile .value {
    font-size: var(--wa-font-size-2xl);
    font-weight: var(--wa-font-weight-semibold);
    font-variant-numeric: tabular-nums;
    line-height: 1.1;
  }
  .tile .quiet {
    font-size: var(--wa-font-size-xs);
  }
  .note {
    font-size: var(--wa-font-size-xs);
    margin: var(--wa-space-2xs) 0 var(--wa-space-m);
  }
  .grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(26rem, 100%), 1fr));
    gap: var(--wa-space-m);
  }
  h2 {
    margin: 0 0 var(--wa-space-s);
    font-size: var(--wa-font-size-m);
  }
  .row {
    display: flex;
    align-items: baseline;
    gap: var(--wa-space-s);
  }
  .grow {
    flex: 1;
  }
  .list {
    list-style: none;
    margin: 0;
    padding: 0;
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-xs);
  }
  .list li {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-2xs) var(--wa-space-xs);
    min-width: 0;
  }
  .title {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .meta {
    font-size: var(--wa-font-size-xs);
  }
  .member .who {
    flex: 1;
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-2xs) var(--wa-space-xs);
  }
  .avatar {
    font-size: var(--wa-font-size-l);
  }
  .num {
    font-variant-numeric: tabular-nums;
    font-size: var(--wa-font-size-s);
  }
  .check .ok {
    color: var(--wa-color-success-on-quiet);
  }
  .check .warn {
    color: var(--wa-color-warning-on-quiet);
  }
  .check span {
    flex: 1;
  }
  .url {
    overflow-wrap: anywhere;
  }
</style>
