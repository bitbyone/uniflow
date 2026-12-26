<script lang="ts">
  import { tick } from 'svelte'
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { value } from '#lib/dom.ts'
  import { money } from '#lib/format.ts'
  import { slackLink } from '#lib/project.ts'
  import { q } from '#lib/queries.ts'
  import type { Question } from '#lib/types.ts'
  import Card from '#lib/ui/Card.svelte'
  import ErrorNote from '#lib/ui/ErrorNote.svelte'
  import Page from '#lib/ui/Page.svelte'
  import State from '#lib/ui/State.svelte'
  import Collaboration from './Collaboration.svelte'
  import Message from './Message.svelte'
  import RunItem from './RunItem.svelte'

  let { data } = $props()

  // The thread, how the task's personas worked together, or a run's log.
  let view = $state('thread')

  const detail = createQuery(() => q.task(data.id))
  const task = $derived(detail.data?.task)
  const questions = $derived(new Map((detail.data?.questions ?? []).map((x) => [x.id, x])))
  const runs = $derived([...(detail.data?.runs ?? [])].reverse())
  const active = $derived(!!task && ['QUEUED', 'RUNNING', 'WAITING_HUMAN'].includes(task.state))

  const slack = $derived(task?.slack_thread_ts ? slackLink(task.slack_channel, task.slack_thread_ts) : '')
  const cost = $derived(runs.reduce((n, r) => n + (r.usage?.cost ?? 0), 0))
  const currency = $derived(runs.find((r) => r.usage?.currency)?.usage.currency)

  // The log shown is the latest run's, unless the person picks another.
  let picked = $state(0)
  const logRun = $derived(picked || runs[0]?.id || 0)
  const logs = createQuery(() => ({ ...q.logs(logRun), enabled: logRun > 0 }))
  let logBox = $state<HTMLPreElement>()
  $effect(() => {
    if (logs.data && logBox) void tick().then(() => logBox?.scrollTo({ top: logBox.scrollHeight }))
  })

  // What the picked run was given to work with.
  const given = createQuery(() => ({ ...q.given(logRun), enabled: logRun > 0 }))

  const servers = createQuery(() => ({ ...q.givenMCP(logRun), enabled: logRun > 0 }))

  let reply = $state('')
  const post = createMutation(() => ({
    mutationFn: (text: string) => api.post(data.id, text),
    onSuccess: () => (reply = ''),
  }))
  const answer = createMutation(() => ({
    mutationFn: ({ question, option }: { question: Question; option: string }) => api.answer(question.id, option),
  }))
  const close = createMutation(() => ({ mutationFn: () => api.close(data.id) }))
  const error = $derived(post.error ?? answer.error ?? close.error ?? detail.error)

  function send(e: SubmitEvent) {
    e.preventDefault()
    if (reply.trim()) post.mutate(reply.trim())
  }
</script>

{#if task && detail.data}
  {@const project = detail.data.project}
  {@const flow = detail.data.flow}
  <Page title={task.title} name="#{task.id}" crumbs={[{ label: project.name, href: `/projects/${project.id}` }, { label: 'Tasks', href: `/projects/${project.id}/tasks` }]}
    tabs={[
      { label: 'Thread', value: 'thread', count: detail.data.messages?.length ?? 0 },
      { label: 'Collaboration', value: 'collaboration' },
      { label: 'Log', value: 'log' },
    ]} tab={view} ontab={(v) => (view = v)}>
    {#snippet subtitle()}
      <span>By {task.created_by}{#if task.from_task}{' '}from <a href="/tasks/{task.from_task}">#{task.from_task}</a>{/if}, <wa-relative-time date={task.created_at} sync></wa-relative-time></span>
      {#if task.status_text && active}<span>· {task.status_text}</span>{/if}
    {/snippet}
    {#snippet actions()}
      {#if slack}<wa-button href={slack} target="_blank"><wa-icon slot="start" name="slack"></wa-icon> Open in Slack</wa-button>{/if}
      {#if active}
        <wa-button loading={close.isPending} onclick={() => close.mutate()}><wa-icon slot="start" name="check"></wa-icon> Close task</wa-button>
      {/if}
    {/snippet}

    <ErrorNote {error} />

    {#if view === 'collaboration'}
      <Collaboration taskId={task.id} lead={task.lead || project.persona} team={[project.persona, ...(project.team ?? [])]} />
    {:else}
      <div class="two">
        {#if view === 'thread'}
          <Card title="Thread" flush>
            {#snippet actions()}<State state={task.state} />{/snippet}
            {#each detail.data.messages ?? [] as m (m.id)}
              <Message message={m} question={m.question_id ? questions.get(m.question_id) : undefined} onanswer={(question, option) => answer.mutate({ question, option })} />
            {/each}
            <form class="reply" onsubmit={send}>
              <wa-input class="grow" value={reply} oninput={(e: Event) => (reply = value(e))}
                placeholder={active ? 'Write to the agent' : 'A new message reopens the task'}></wa-input>
              <wa-button variant="brand" type="submit" loading={post.isPending} disabled={!reply.trim()}><wa-icon slot="start" name="paper-plane"></wa-icon> Send</wa-button>
            </form>
          </Card>
        {:else}
          <Card title="Log" hint={logRun ? `run #${logRun}` : ''}>
            <pre class="log wrap" bind:this={logBox}>{(logs.data ?? []).map((l) => l.line).join('\n') || 'Nothing yet.'}</pre>
          </Card>
        {/if}

        <div class="stack">
          <Card title="Details">
            <dl class="facts">
              <dt>State</dt><dd><State state={task.state} /></dd>
              <dt>Project</dt><dd><a href="/projects/{project.id}">{project.name}</a></dd>
              {#if flow}
                <dt>Flow</dt><dd><a href="/projects/{project.id}/flows/{encodeURIComponent(flow.name)}">{flow.name}</a>
                  {#if flow.step}<span class="quiet">at {flow.step}{(flow.visits[flow.step] ?? 0) > 1 ? `, round ${flow.visits[flow.step]}` : ''}</span>{:else if flow.ended}<span class="quiet">{flow.ended}</span>{/if}</dd>
              {:else if task.lead}<dt>Led by</dt><dd>{task.lead}</dd>{/if}
              <dt>Cost</dt><dd class="num">{money(cost, currency)}</dd>
            </dl>
          </Card>

          <Card title="Runs" flush>
            <ul class="list">
              {#each runs as r (r.id)}
                <RunItem run={r} picked={r.id === logRun} onlog={() => {
                  picked = r.id
                  view = 'log'
                }} />
              {:else}
                <li class="quiet">No runs.</li>
              {/each}
            </ul>
          </Card>

          {#if given.data?.length}
            <Card title="Skills and knowledge" hint="run #{logRun}" flush>
              <ul class="list">
                {#each given.data as g (g.path)}
                  <li title={g.description}>
                    <wa-icon name={g.kind === 'skill' ? 'wand-magic-sparkles' : 'book'} class="quiet"></wa-icon>
                    <span class="grow cut">{g.name}</span>
                    {#if g.always}<span class="tag">in the prompt</span>{/if}
                    {#if g.commit}<code class="quiet">{g.commit.slice(0, 7)}</code>{/if}
                  </li>
                {/each}
              </ul>
            </Card>
          {/if}

          {#if servers.data?.length}
            <Card title="MCP servers" hint="run #{logRun}" flush>
              <ul class="list">
                {#each servers.data as s (s.name)}
                  <li title={s.tools?.join(', ')}>
                    <wa-icon name="plug" class="quiet"></wa-icon>
                    <span class="grow cut">{s.name}</span>
                    <span class="quiet small">{s.tools?.length} tools</span>
                  </li>
                {/each}
              </ul>
            </Card>
          {/if}
        </div>
      </div>
    {/if}
  </Page>
{:else if detail.error}
  <Page title="Task #{data.id}"><ErrorNote error={detail.error} /></Page>
{/if}

<style>
  .reply {
    display: flex;
    gap: 8px;
    padding: 12px var(--uf-card-pad);
    border-top: 1px solid var(--uf-line);
  }
  .log {
    max-height: calc(100dvh - 16rem);
  }
  /* A phone: the reply is always at hand, above the tab bar. */
  @media (max-width: 700px) {
    .reply {
      position: sticky;
      bottom: calc(var(--uf-tabbar) + env(safe-area-inset-bottom));
      z-index: 5;
      background: var(--uf-card);
    }
  }
</style>
