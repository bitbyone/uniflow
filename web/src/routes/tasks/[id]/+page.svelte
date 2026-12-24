<script lang="ts">
  import { tick } from 'svelte'
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { value } from '#lib/dom.ts'
  import { emoji, pct, stateLabel, stateVariant, tokens } from '#lib/format.ts'
  import { q } from '#lib/queries.ts'
  import type { Question } from '#lib/types.ts'
  import Collaboration from './Collaboration.svelte'

  let { data } = $props()

  // The thread, or how the task's personas worked together.
  let view = $state<'thread' | 'collaboration'>('thread')

  const detail = createQuery(() => q.task(data.id))
  const task = $derived(detail.data?.task)
  const questions = $derived(new Map((detail.data?.questions ?? []).map((x) => [x.id, x])))
  const runs = $derived([...(detail.data?.runs ?? [])].reverse())
  const active = $derived(!!task && ['QUEUED', 'RUNNING', 'WAITING_HUMAN'].includes(task.state))

  // The log shown is the latest run's, unless the person picks another.
  let picked = $state(0)
  const logRun = $derived(picked || runs[0]?.id || 0)
  const logs = createQuery(() => ({ ...q.logs(logRun), enabled: logRun > 0 }))
  let logBox = $state<HTMLPreElement>()
  $effect(() => {
    if (logs.data) void tick().then(() => logBox?.scrollTo({ top: logBox.scrollHeight }))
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
  <div class="page-title">
    <wa-button size="s" appearance="plain" href="/tasks"><wa-icon name="arrow-left" label="Tasks"></wa-icon></wa-button>
    <h1>#{task.id} {task.title}</h1>
    {#if active}
      <wa-button size="s" loading={close.isPending} onclick={() => close.mutate()}>
        <wa-icon slot="start" name="check"></wa-icon> Close task
      </wa-button>
    {/if}
  </div>
  <div class="meta">
    <wa-badge variant={stateVariant[task.state]} appearance="outlined" pill>{stateLabel(task.state)}</wa-badge>
    <a href="/projects/{detail.data.project.id}">{detail.data.project.name}</a>
    {#if detail.data.flow}
      {@const fr = detail.data.flow}
      <span class="quiet">flow <a href="/projects/{detail.data.project.id}/flows/{encodeURIComponent(fr.name)}">{fr.name}</a>
        {#if fr.step}· step <b>{fr.step}</b>{#if (fr.visits[fr.step] ?? 0) > 1}, round {fr.visits[fr.step]}{/if}{:else if fr.ended}· {fr.ended}{/if}</span>
    {:else if task.lead}<span class="quiet">led by {task.lead}</span>{/if}
    <span class="quiet">by {task.created_by} · <wa-relative-time date={task.created_at} sync></wa-relative-time></span>
    {#if task.slack_thread_ts}<span class="quiet">· Slack {task.slack_channel}/{task.slack_thread_ts}</span>{/if}
    {#if task.status_text && active}<span><wa-icon name="hourglass-half"></wa-icon> {task.status_text}</span>{/if}
  </div>
  {#if error}<wa-callout variant="danger" size="s">{error.message}</wa-callout>{/if}

  <nav class="views">
    <button class:active={view === 'thread'} onclick={() => (view = 'thread')}><wa-icon name="list-check"></wa-icon> Thread</button>
    <button class:active={view === 'collaboration'} onclick={() => (view = 'collaboration')}><wa-icon name="users"></wa-icon> Collaboration</button>
  </nav>

  {#if view === 'collaboration'}
    <Collaboration taskId={task.id} lead={task.lead || detail.data.project.persona} team={[detail.data.project.persona, ...(detail.data.project.team ?? [])]} />
  {:else}
  <div class="layout">
    <section class="panel thread">
      <h2>Thread</h2>
      {#each detail.data.messages ?? [] as m (m.id)}
        {@const question = m.question_id ? questions.get(m.question_id) : undefined}
        <article class="msg {m.author.kind} {m.kind}">
          <header>
            <span class="avatar">{m.author.kind === 'human' ? '👤' : emoji(m.author.icon)}</span>
            <b>{m.author.display_name}</b>
            {#if m.to}<span class="to"><wa-icon name="arrow-right"></wa-icon> {m.to}</span>{/if}
            {#if m.kind}<wa-tag size="s" appearance="outlined">{({ handoff: 'hands over', result: 'hands back', note: 'between agents' } as Record<string, string>)[m.kind]}</wa-tag>{/if}
            <span class="quiet"><wa-relative-time date={m.created_at} sync></wa-relative-time></span>
          </header>
          <div class="text">{m.text}</div>
          {#if m.attachment_id}<img src={api.attachmentURL(m.attachment_id)} alt={m.text} />{/if}
          {#if question && m.author.kind !== 'human'}
            {#if question.answered_at}
              <div class="quiet"><wa-icon name="circle-check"></wa-icon> answered by {question.answered_by}</div>
            {:else}
              {@const options = question.options ?? []}
              {#if options.some((o) => o.detail)}
                <div class="choices">
                  {#each options as option (option.label)}
                    <div class="choice">
                      <div class="grow">
                        <b>{option.label}</b>
                        {#if option.detail}<div class="text quiet">{option.detail}</div>{/if}
                      </div>
                      <wa-button size="s" variant="brand" onclick={() => answer.mutate({ question, option: option.label })}>Choose</wa-button>
                    </div>
                  {/each}
                  <span class="quiet">or reply below</span>
                </div>
              {:else}
                <div class="options">
                  {#each options as option (option.label)}
                    <wa-button size="s" variant="brand" onclick={() => answer.mutate({ question, option: option.label })}>{option.label}</wa-button>
                  {/each}
                  <span class="quiet">or reply below</span>
                </div>
              {/if}
            {/if}
          {/if}
        </article>
      {/each}
      <form class="reply" onsubmit={send}>
        <wa-input size="s" class="grow" value={reply} oninput={(e: Event) => (reply = value(e))}
          placeholder={active ? 'Write to the agent (for debugging; normally in Slack)' : 'A new message reopens the task'}></wa-input>
        <wa-button size="s" variant="brand" type="submit" loading={post.isPending} disabled={!reply.trim()}>
          <wa-icon name="paper-plane" label="Send"></wa-icon>
        </wa-button>
      </form>
    </section>

    <aside>
      <section class="panel">
        <h2>Runs</h2>
        {#each runs as r (r.id)}
          <div class="run" class:selected={r.id === logRun}>
            <div class="row run-head">
              <wa-badge variant={stateVariant[r.state]} appearance="outlined" pill>{r.state}</wa-badge>
              <b>#{r.id}</b>
              <span class="quiet grow what">{r.persona} · {r.agent}{r.model ? ` / ${r.model}` : ''} · {r.env}</span>
              <wa-button size="s" appearance="plain" onclick={() => (picked = r.id)}>
                <wa-icon name="terminal" label="Show log"></wa-icon>
              </wa-button>
            </div>
            <div class="quiet">
              {r.worker_id ? `on ${r.worker_id}` : 'waiting for a worker'} ·
              <wa-relative-time date={r.started_at ?? r.created_at} sync></wa-relative-time>
            </div>
            {#if r.usage?.turns || r.usage?.context_size}
              {@const u = r.usage}
              <div class="quiet usage">
                {u.turns} {u.turns === 1 ? 'turn' : 'turns'}
                {#if u.input_tokens || u.output_tokens}
                  · {tokens(u.input_tokens + u.cached_read_tokens + u.cached_write_tokens)} in, {tokens(u.output_tokens)} out
                {/if}
                {#if u.context_size} · context {pct(u.context_used, u.context_size)}% of {tokens(u.context_size)}{/if}
                {#if u.currency} · <wa-format-number type="currency" currency={u.currency} value={u.cost}></wa-format-number>{/if}
              </div>
            {/if}
            {#if r.attach_command}
              <div class="attach"><code>{r.attach_command}</code><wa-copy-button value={r.attach_command}></wa-copy-button></div>
            {/if}
            {#if r.error}<div class="error">{r.error}</div>{/if}
          </div>
        {:else}
          <p class="quiet">No runs.</p>
        {/each}
      </section>
      {#if given.data?.length}
        <section class="panel">
          <h2>Skills and knowledge <span class="quiet">run #{logRun}</span></h2>
          {#each given.data as g (g.path)}
            <div class="given" title={g.description}>
              <wa-icon name={g.kind === 'skill' ? 'wand-magic-sparkles' : 'book'}></wa-icon>
              <span class="what grow">{g.name}</span>
              {#if g.always}<span class="quiet">in the prompt</span>{/if}
              {#if g.commit}<code>{g.commit.slice(0, 7)}</code>{/if}
            </div>
          {/each}
        </section>
      {/if}
      {#if servers.data?.length}
        <section class="panel">
          <h2>MCP servers <span class="quiet">run #{logRun}</span></h2>
          {#each servers.data as s (s.name)}
            <div class="given" title={s.tools?.join(', ')}>
              <wa-icon name="plug"></wa-icon>
              <span class="what grow">{s.name}</span>
              <span class="quiet">{s.tools?.length} tools</span>
            </div>
          {/each}
        </section>
      {/if}
      <section class="panel">
        <h2>Log {#if logRun}<span class="quiet">run #{logRun}</span>{/if}</h2>
        <pre class="log" bind:this={logBox}>{(logs.data ?? []).map((l) => l.line).join('\n') || 'Nothing yet.'}</pre>
      </section>
    </aside>
  </div>
  {/if}
{:else if detail.error}
  <wa-callout variant="danger">{detail.error.message}</wa-callout>
{:else}
  <wa-spinner></wa-spinner>
{/if}

<style>
  .views {
    display: flex;
    gap: var(--wa-space-2xs);
    margin: var(--wa-space-s) 0 var(--wa-space-m);
    border-bottom: 1px solid var(--wa-color-surface-border);
  }
  .views button {
    display: flex;
    align-items: center;
    gap: var(--wa-space-xs);
    padding: var(--wa-space-xs) var(--wa-space-s);
    font: inherit;
    color: var(--wa-color-text-quiet);
    background: none;
    border: none;
    border-bottom: 2px solid transparent;
    margin-bottom: -1px;
    cursor: pointer;
  }
  .views button.active {
    color: var(--wa-color-text-normal);
    font-weight: var(--wa-font-weight-semibold);
    border-bottom-color: var(--wa-color-brand-border-loud);
  }
  .meta {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-s);
    margin: calc(-1 * var(--wa-space-s)) 0 var(--wa-space-m);
  }
  .layout {
    display: grid;
    grid-template-columns: minmax(0, 3fr) minmax(0, 2fr);
    gap: var(--wa-space-m);
    align-items: start;
  }
  @media (max-width: 900px) {
    .layout {
      grid-template-columns: minmax(0, 1fr);
    }
  }
  /* A phone: a long title in three lines at most, and the reply always at
     hand, above the tab bar. */
  @media (max-width: 700px) {
    h1 {
      display: -webkit-box;
      -webkit-line-clamp: 3;
      line-clamp: 3;
      -webkit-box-orient: vertical;
      overflow: hidden;
      overflow-wrap: anywhere;
      flex: 1 1 0;
      min-width: 0;
    }
    .meta {
      margin-top: 0;
      gap: var(--wa-space-xs);
    }
    .reply {
      position: sticky;
      bottom: calc(3.75rem + env(safe-area-inset-bottom));
      z-index: 5;
      flex-wrap: nowrap;
      margin: 0 calc(-1 * var(--wa-space-m)) calc(-1 * var(--wa-space-m));
      padding: var(--wa-space-s) var(--wa-space-m);
      background: var(--wa-color-surface-default);
      border-top: 1px solid var(--wa-color-surface-border);
      border-radius: 0 0 var(--wa-panel-border-radius) var(--wa-panel-border-radius);
    }
    .reply .grow {
      min-width: 0;
    }
    .log {
      max-height: 20rem;
    }
  }
  aside {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-m);
  }
  .thread {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-m);
  }
  .msg {
    border-left: 3px solid var(--wa-color-neutral-border-normal);
    padding-left: var(--wa-space-s);
  }
  .msg.agent {
    border-color: var(--wa-color-brand-border-loud);
  }
  .msg.human {
    border-color: var(--wa-color-success-border-loud);
  }
  .msg.note {
    border-style: dashed;
    opacity: 0.85;
  }
  .to {
    font-weight: var(--wa-font-weight-semibold);
  }
  .msg header {
    display: flex;
    align-items: baseline;
    gap: var(--wa-space-xs);
  }
  .text {
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    margin: var(--wa-space-3xs) 0 var(--wa-space-xs);
  }
  .msg img {
    max-width: 100%;
    border-radius: var(--wa-border-radius-m);
    background: white;
  }
  .choices {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-xs);
  }
  .choice {
    display: flex;
    align-items: flex-start;
    gap: var(--wa-space-s);
    padding: var(--wa-space-s);
    border: var(--wa-border-width-s) solid var(--wa-color-surface-border);
    border-radius: var(--wa-border-radius-m);
  }
  .choice .text {
    margin: var(--wa-space-3xs) 0 0;
  }
  .options,
  .reply,
  .row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-xs);
  }
  .grow {
    flex: 1;
  }
  .run-head {
    flex-wrap: nowrap;
  }
  .what {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .attach code {
    min-width: 0;
    overflow-wrap: anywhere;
  }
  .given {
    display: flex;
    align-items: center;
    gap: var(--wa-space-xs);
    font-size: var(--wa-font-size-s);
  }
  .run {
    padding: var(--wa-space-xs) 0;
    border-bottom: 1px solid var(--wa-color-surface-border);
  }
  .run:last-child {
    border-bottom: 0;
  }
  .run.selected b {
    color: var(--wa-color-brand-on-quiet);
  }
  .attach {
    display: flex;
    align-items: center;
    gap: var(--wa-space-xs);
    margin-top: var(--wa-space-2xs);
  }
  .error {
    color: var(--wa-color-danger-on-quiet);
  }
  .log {
    max-height: 28rem;
    overflow: auto;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    margin: 0;
    font-size: var(--wa-font-size-xs);
  }
</style>
