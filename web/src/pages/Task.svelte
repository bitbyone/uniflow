<script lang="ts">
  import { onDestroy, tick } from 'svelte'
  import { api } from '../lib/api'
  import { refetching, subscribe } from '../lib/live.svelte'
  import { ago, emoji } from '../lib/format'
  import type { LogLine, Question, Run, TaskDetail } from '../lib/types'

  let { id }: { id: number } = $props()

  let detail = $state<TaskDetail | null>(null)
  let error = $state('')
  let reply = $state('')
  let logs = $state<LogLine[]>([])
  let logRun = $state(0)
  let logBox = $state<HTMLPreElement>()

  const questions = $derived(new Map((detail?.questions ?? []).map((q) => [q.id, q])))
  const runs = $derived([...(detail?.runs ?? [])].reverse())
  const active = $derived(detail ? ['QUEUED', 'RUNNING', 'WAITING_HUMAN'].includes(detail.task.state) : false)

  const stop = refetching(async () => {
    try {
      detail = await api.task(id)
      const latest = detail.runs?.at(-1)
      if (latest && latest.id !== logRun) {
        logRun = latest.id
        logs = []
        await loadLogs()
      }
    } catch (e) {
      error = (e as Error).message
    }
  }, (e) => e.task_id === id && e.kind !== 'run.log')

  const stopLogs = subscribe((e) => {
    if (e.kind === 'run.log' && e.id === logRun) void loadLogs()
  })
  onDestroy(() => {
    stop()
    stopLogs()
  })

  async function loadLogs() {
    const run = logRun
    const more = (await api.logs(run, logs.at(-1)?.id ?? 0)) ?? []
    // Fetches overlap when events come quickly; keep each line once.
    const last = logs.at(-1)?.id ?? 0
    const fresh = more.filter((l) => l.id > last)
    if (run !== logRun || fresh.length === 0) return
    logs = [...logs, ...fresh].slice(-2000)
    await tick()
    logBox?.scrollTo({ top: logBox.scrollHeight })
  }

  function showLogs(r: Run) {
    logRun = r.id
    logs = []
    void loadLogs()
  }

  async function act(f: () => Promise<unknown>) {
    error = ''
    try {
      await f()
    } catch (e) {
      error = (e as Error).message
    }
  }

  async function send(ev: SubmitEvent) {
    ev.preventDefault()
    const text = reply.trim()
    if (!text) return
    await act(() => api.post(id, text))
    reply = ''
  }

  const answer = (q: Question, o: string) => act(() => api.answer(q.id, o))
</script>

{#if detail}
  {@const t = detail.task}
  <div class="row" style="margin-bottom:16px">
    <a href="#/tasks" class="muted">← Tasks</a>
  </div>
  <div class="row" style="align-items:flex-start; margin-bottom: 16px">
    <div class="grow">
      <h1 style="margin-bottom:4px">#{t.id} {t.title}</h1>
      <div class="row muted small">
        <span class="badge s-{t.state}">{t.state.replace('_', ' ')}</span>
        <span>{detail.project.name}</span>
        <span>· by {t.created_by} · {ago(t.created_at)}</span>
        {#if t.slack_thread_ts}<span>· Slack thread {t.slack_channel}/{t.slack_thread_ts}</span>{/if}
      </div>
      {#if t.status_text && active}<p style="margin:8px 0 0">⏳ {t.status_text}</p>{/if}
    </div>
    {#if active}<button onclick={() => act(() => api.close(id))}>Close task</button>{/if}
  </div>
  {#if error}<p class="error">{error}</p>{/if}

  <div class="layout">
    <section class="panel stack thread">
      <h2>Thread</h2>
      {#each detail.messages ?? [] as m (m.id)}
        {@const q = m.question_id ? questions.get(m.question_id) : undefined}
        <div class="msg {m.author.kind}">
          <div class="who">
            <span class="avatar">{m.author.kind === 'human' ? '👤' : emoji(m.author.icon)}</span>
            <b>{m.author.display_name}</b>
            <span class="muted small">{ago(m.created_at)}</span>
          </div>
          <div class="text">{m.text}</div>
          {#if m.attachment_id}<img src={api.attachmentURL(m.attachment_id)} alt={m.text} />{/if}
          {#if q && m.author.kind === 'agent'}
            {#if q.answered_at}
              <div class="muted small">✅ answered by {q.answered_by}</div>
            {:else}
              <div class="row">
                {#each q.options ?? [] as o}<button class="primary" onclick={() => answer(q, o)}>{o}</button>{/each}
                <span class="muted small">or reply below</span>
              </div>
            {/if}
          {/if}
        </div>
      {/each}
      <form class="row" onsubmit={send}>
        <input class="grow" style="width:auto" bind:value={reply}
          placeholder={active ? 'Write to the agent (debug; normally in Slack)' : 'A new message reopens the task'} />
        <button class="primary" disabled={!reply.trim()}>Send</button>
      </form>
    </section>

    <aside class="stack">
      <section class="panel">
        <h2>Runs</h2>
        {#each runs as r (r.id)}
          <div class="run" class:selected={r.id === logRun}>
            <div class="row">
              <span class="badge s-{r.state}">{r.state}</span>
              <b>#{r.id}</b>
              <span class="muted small">{r.persona} · {r.agent}{r.model ? ` / ${r.model}` : ''} · {r.env}</span>
              <span class="grow"></span>
              <button class="small" onclick={() => showLogs(r)}>Logs</button>
            </div>
            <div class="muted small">
              {r.worker_id ? `on ${r.worker_id}` : 'waiting for a worker'} · {ago(r.started_at ?? r.created_at)}
            </div>
            {#if r.attach_command}<pre title="Attach to the session">{r.attach_command}</pre>{/if}
            {#if r.error}<div class="error small">{r.error}</div>{/if}
          </div>
        {:else}
          <p class="muted">No runs.</p>
        {/each}
      </section>
      <section class="panel">
        <h2>Log {#if logRun}<span class="muted small">run #{logRun}</span>{/if}</h2>
        <pre class="log" bind:this={logBox}>{logs.map((l) => l.line).join('\n') || 'Nothing yet.'}</pre>
      </section>
    </aside>
  </div>
{:else if error}
  <p class="error">{error}</p>
{:else}
  <p class="muted">Loading…</p>
{/if}

<style>
  .layout { display: grid; grid-template-columns: minmax(0, 3fr) minmax(0, 2fr); gap: 16px; align-items: start; }
  @media (max-width: 860px) { .layout { grid-template-columns: minmax(0, 1fr); } }
  .msg { border-left: 3px solid var(--border); padding: 2px 0 2px 12px; }
  .msg.agent { border-color: var(--accent); }
  .msg.human { border-color: var(--ok); }
  .msg.system { border-color: var(--muted); }
  .who { display: flex; gap: 8px; align-items: baseline; }
  .avatar { width: 20px; text-align: center; }
  .text { white-space: pre-wrap; overflow-wrap: anywhere; margin: 2px 0 6px; }
  .msg img { max-width: 100%; border-radius: 6px; border: 1px solid var(--border); background: #fff; }
  .run { padding: 8px 0; border-bottom: 1px solid var(--border); }
  .run:last-child { border-bottom: 0; }
  .run.selected b { color: var(--accent); }
  .log { max-height: 420px; overflow: auto; white-space: pre-wrap; overflow-wrap: anywhere; margin: 0; }
  button.small { padding: 2px 8px; font-size: 12px; }
</style>
