<script lang="ts">
  import { onDestroy } from 'svelte'
  import { api } from '../lib/api'
  import { refetching } from '../lib/live.svelte'
  import { ago, bytes, pct } from '../lib/format'
  import type { Worker, WorkerSettings } from '../lib/types'

  let workers = $state<Worker[]>([])
  let editing = $state<{ id: string; s: WorkerSettings; envs: string; agents: string } | null>(null)
  let error = $state('')

  const pending = $derived(workers.filter((w) => !w.approved))
  const approved = $derived(workers.filter((w) => w.approved))
  const here = `${location.protocol}//${location.host}`

  const stop = refetching(async () => {
    workers = (await api.workers()) ?? []
  }, (e) => e.kind === 'worker.updated')
  onDestroy(stop)

  async function act(f: () => Promise<unknown>) {
    error = ''
    try {
      await f()
    } catch (e) {
      error = (e as Error).message
    }
  }

  function edit(w: Worker) {
    const s = $state.snapshot(w.settings)
    editing = { id: w.id, s, envs: (s.envs ?? []).join(', '), agents: (s.agents ?? []).join(', ') }
  }

  const list = (v: string) => v.split(',').map((x) => x.trim()).filter(Boolean)

  async function save(ev: SubmitEvent) {
    ev.preventDefault()
    if (!editing) return
    const e = editing
    await act(async () => {
      await api.configureWorker(e.id, { ...e.s, envs: list(e.envs), agents: list(e.agents) })
      editing = null
    })
  }

  function remove(w: Worker) {
    if (confirm(`Remove worker ${w.id}? It has to register again to come back.`)) void act(() => api.removeWorker(w.id))
  }
</script>

<h1>Workers</h1>
{#if error}<p class="error">{error}</p>{/if}

<details class="panel add" open={workers.length === 0}>
  <summary><b>Add a worker</b></summary>
  <p class="muted">On the machine that is to run agents (with unibox and tmux), after <code>make install</code>:</p>
  <pre>uniworker register {here}
uniworker start</pre>
  <p class="muted small">It shows up here; approve it and set it up.</p>
</details>

{#if pending.length}
  <div class="panel stack" style="margin-bottom:16px">
    <h2>Waiting for approval</h2>
    {#each pending as w (w.id)}
      <div class="row">
        <b>{w.id}</b>
        <span class="muted small">{w.hostname} · registered {ago(w.registered_at)}</span>
        <span class="badge {w.status.online ? 's-online' : 's-offline'}">{w.status.online ? 'online' : 'offline'}</span>
        <span class="grow"></span>
        <button class="primary" onclick={() => act(() => api.approveWorker(w.id))}>Approve</button>
        <button onclick={() => remove(w)}>Reject</button>
      </div>
    {/each}
  </div>
{/if}

<div class="grid">
  {#each approved as w (w.id)}
    {@const m = w.status.metrics}
    <div class="panel stack">
      <div class="row">
        <b>{w.id}</b>
        <span class="badge {w.status.online ? 's-online' : 's-offline'}">{w.status.online ? 'online' : 'offline'}</span>
        <span class="grow"></span>
        <span class="muted small">{w.settings.runner}{w.status.version ? ` · ${w.status.version}` : ''}</span>
      </div>
      <div class="muted small">{w.hostname}{w.status.last_seen ? ` · seen ${ago(w.status.last_seen)}` : ''}</div>
      {#if w.status.online}
        {#each [['CPU', Math.round(m.cpu_percent), ''], ['Memory', pct(m.mem_used_bytes, m.mem_total_bytes), `${bytes(m.mem_used_bytes)} / ${bytes(m.mem_total_bytes)}`], ['Disk', pct(m.disk_used_bytes, m.disk_total_bytes), `${bytes(m.disk_used_bytes)} / ${bytes(m.disk_total_bytes)}`]] as [label, value, detail]}
          <div>
            <div class="row small"><span>{label}</span><span class="grow"></span><span class="muted">{detail} {value}%</span></div>
            <div class="bar"><div style="width:{value}%"></div></div>
          </div>
        {/each}
      {/if}
      <div class="small">
        Slots: <b>{w.status.running?.length ?? 0}</b> / {w.settings.slots} busy
        {#if w.status.running?.length}<span class="muted">(runs {w.status.running.join(', ')})</span>{/if}
      </div>
      <div class="small muted">Envs: {w.settings.envs?.join(', ') || 'any'} · Agents: {w.settings.agents?.join(', ') || 'any'}</div>

      {#if editing?.id === w.id}
        <form class="stack" onsubmit={save}>
          <div class="cols">
            <label>Runner
              <select bind:value={editing.s.runner}>
                <option value="unibox">unibox (real agents)</option>
                <option value="demo">demo (scripted, for testing)</option>
              </select>
            </label>
            <label>Slots<input type="number" min="1" bind:value={editing.s.slots} /></label>
            <label>unibox envs<input bind:value={editing.envs} placeholder="any" /></label>
            <label>Agents<input bind:value={editing.agents} placeholder="any" /></label>
            <label>SSH host (to attach)<input bind:value={editing.s.ssh_host} placeholder="box.tailnet.ts.net" /></label>
            <label>Heartbeat (s)<input type="number" min="1" bind:value={editing.s.heartbeat_seconds} /></label>
            <label>MCP listens on<input bind:value={editing.s.mcp_listen} /></label>
            <label>MCP URL for sandboxes<input bind:value={editing.s.mcp_public_url} /></label>
            {#if editing.s.runner === 'demo'}
              <label>Demo step (ms)<input type="number" min="0" bind:value={editing.s.demo_step_millis} /></label>
            {/if}
          </div>
          <div class="row">
            <button class="primary">Save</button>
            <button type="button" onclick={() => (editing = null)}>Cancel</button>
            <span class="grow"></span>
            <button type="button" class="danger" onclick={() => remove(w)}>Remove worker</button>
          </div>
        </form>
      {:else}
        <div class="row"><button onclick={() => edit(w)}>Settings</button></div>
      {/if}
    </div>
  {/each}
</div>

<style>
  .add { margin-bottom: 16px; }
  .add summary { cursor: pointer; }
  .grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(360px, 100%), 1fr)); gap: 16px; }
  .cols { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(150px, 100%), 1fr)); gap: 10px; }
  .bar { height: 6px; background: var(--panel-2); border-radius: 3px; overflow: hidden; }
  .bar div { height: 100%; background: var(--accent); }
  .danger { color: var(--bad); }
</style>
