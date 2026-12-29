<script lang="ts">
  import { tick } from 'svelte'
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { value } from '#lib/dom.ts'
  import { money } from '#lib/format.ts'
  import { q } from '#lib/queries.ts'
  import { openInSlack } from '#lib/slack/link.ts'
  import type { Question } from '#lib/types.ts'
  import Actions from '#lib/ui/Actions.svelte'
  import Card from '#lib/ui/Card.svelte'
  import ErrorNote from '#lib/ui/ErrorNote.svelte'
  import Page from '#lib/ui/Page.svelte'
  import State from '#lib/ui/State.svelte'
  import AgentItem from './AgentItem.svelte'
  import Collaboration from './Collaboration.svelte'
  import Message from './Message.svelte'

  let { data } = $props()

  // What was said, how the personas worked together, or a run's log.
  let view = $state('conversation')

  const detail = createQuery(() => q.thread(data.id))
  const now = createQuery(() => q.now())
  const channels = createQuery(() => q.channels())
  const personas = createQuery(() => q.personas())
  const personaOf = (name?: string) => personas.data?.find((p) => p.name === name)
  const thread = $derived(detail.data?.thread)
  const questions = $derived(new Map((detail.data?.questions ?? []).map((x) => [x.id, x])))
  const runs = $derived([...(detail.data?.runs ?? [])].reverse())
  // By who they were, whoever started last first.
  const agents = $derived([...Map.groupBy(runs, (r) => r.persona)])
  const asking = $derived(new Set((detail.data?.questions ?? []).filter((x) => !x.answered_at).map((x) => x.run_id)))
  const active = $derived(!!thread && ['QUEUED', 'RUNNING', 'WAITING_HUMAN'].includes(thread.state))

  const cost = $derived(runs.reduce((n, r) => n + (r.usage?.cost ?? 0), 0))
  const currency = $derived(runs.find((r) => r.usage?.currency)?.usage.currency)

  // The log shown is of who started last, unless the person picks another.
  let picked = $state(0)
  const logRun = $derived(picked || runs[0]?.id || 0)
  const logOf = $derived(runs.find((r) => r.id === logRun))
  const logName = $derived(personaOf(logOf?.persona)?.display_name ?? logOf?.persona ?? '')
  const logs = createQuery(() => ({ ...q.logs(logRun), enabled: logRun > 0 }))
  let logBox = $state<HTMLPreElement>()
  $effect(() => {
    if (logs.data && logBox) void tick().then(() => logBox?.scrollTo({ top: logBox.scrollHeight }))
  })

  // What it was given to work with then.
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

{#if thread && detail.data}
  {@const project = detail.data.project}
  {@const flow = detail.data.flow}
  <Page title={thread.title} name="#{thread.id}" crumbs={[{ label: project.name, href: `/projects/${project.id}` }, { label: 'Threads', href: `/projects/${project.id}/threads` }]}
    tabs={[
      { label: 'Conversation', value: 'conversation', count: detail.data.messages?.length ?? 0 },
      { label: 'Collaboration', value: 'collaboration' },
      { label: 'Log', value: 'log' },
    ]} tab={view} ontab={(v) => (view = v)}>
    {#snippet subtitle()}
      <span>By {thread.created_by}{#if thread.from_thread}{' '}from <a href="/threads/{thread.from_thread}">#{thread.from_thread}</a>{/if}, <wa-relative-time date={thread.created_at} sync></wa-relative-time></span>
      {#if thread.status_text && active}<span>· {thread.status_text}</span>{/if}
    {/snippet}
    {#snippet actions()}
      <Actions actions={[
        ...(active ? [{ label: 'Close thread', icon: 'check', loading: close.isPending, onclick: () => close.mutate() }] : []),
        ...(thread.slack_thread_ts ? openInSlack(channels.data, thread.slack_channel, thread.slack_thread_ts) : []),
      ]} />
    {/snippet}

    <ErrorNote {error} />

    {#if view === 'collaboration'}
      <Collaboration threadId={thread.id} lead={thread.lead || project.persona} team={[project.persona, ...(project.team ?? [])]} />
    {:else}
      <div class="two">
        {#if view === 'conversation'}
          <Card title="Conversation" flush>
            {#snippet actions()}<State state={thread.state} />{/snippet}
            {#each detail.data.messages ?? [] as m (m.id)}
              <Message message={m} question={m.question_id ? questions.get(m.question_id) : undefined} onanswer={(question, option) => answer.mutate({ question, option })} />
            {/each}
            <form class="reply" onsubmit={send}>
              <wa-input class="grow" value={reply} oninput={(e: Event) => (reply = value(e))}
                placeholder={active ? 'Write to the agent' : 'A new message reopens the thread'}></wa-input>
              <wa-button variant="brand" type="submit" loading={post.isPending} disabled={!reply.trim()}><wa-icon slot="start" name="paper-plane"></wa-icon> Send</wa-button>
            </form>
          </Card>
        {:else}
          <Card title="Log" hint={logName}>
            <pre class="log wrap" bind:this={logBox}>{(logs.data ?? []).map((l) => l.line).join('\n') || 'Nothing yet.'}</pre>
          </Card>
        {/if}

        <div class="stack">
          <Card title="Details">
            <dl class="facts">
              <dt>Project</dt><dd><a href="/projects/{project.id}">{project.name}</a></dd>
              {#if flow}
                <dt>Flow</dt><dd><a href="/projects/{project.id}/flows/{encodeURIComponent(flow.name)}">{flow.name}</a>
                  {#if flow.step}<span class="quiet">at {flow.step}{(flow.visits[flow.step] ?? 0) > 1 ? `, round ${flow.visits[flow.step]}` : ''}</span>{:else if flow.ended}<span class="quiet">{flow.ended}</span>{/if}</dd>
              {/if}
              <dt>Cost</dt><dd class="num">{money(cost, currency)}</dd>
            </dl>
          </Card>

          <Card title="Agents" flush>
            <ul class="plain">
              {#each agents as [name, rs] (name)}
                <AgentItem runs={rs} now={now.data?.agents.find((a) => a.run_id === rs[0].id)} persona={personaOf(name)} lead={agents.length > 1 && name === (thread.lead || project.persona)} asks={asking.has(rs[0].id)}
                  picked={view === 'log' ? logRun : 0} onlog={(run) => {
                    picked = run
                    view = 'log'
                  }} />
              {:else}
                <li class="none quiet">No one has started yet.</li>
              {/each}
            </ul>
          </Card>

          {#if given.data?.length}
            <Card title="Skills and knowledge" hint={logName} flush>
              <ul class="list">
                {#each given.data as g (g.path)}
                  <li title={g.description}>
                    <wa-icon name={g.kind === 'skill' ? 'wand-magic-sparkles' : 'book'} class="quiet"></wa-icon>
                    <span class="grow cut">{g.name}</span>
                    {#if g.commit}<code class="quiet">{g.commit.slice(0, 7)}</code>{/if}
                  </li>
                {/each}
              </ul>
            </Card>
          {/if}

          {#if servers.data?.length}
            <Card title="MCP servers" hint={logName} flush>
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
  <Page title="Thread #{data.id}"><ErrorNote error={detail.error} /></Page>
{/if}

<style>
  .none {
    padding: var(--wa-space-s) var(--uf-card-pad);
  }
  .reply {
    display: flex;
    gap: var(--uf-space-sm);
    padding: var(--wa-space-s) var(--uf-card-pad);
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
