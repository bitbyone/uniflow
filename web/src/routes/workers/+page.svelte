<script lang="ts">
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { onClosed, value } from '#lib/dom.ts'
  import { pct } from '#lib/format.ts'
  import { q } from '#lib/queries.ts'
  import type { Worker, WorkerSettings } from '#lib/types.ts'

  const workers = createQuery(() => q.workers())
  const pending = $derived((workers.data ?? []).filter((w) => !w.approved))
  const approved = $derived((workers.data ?? []).filter((w) => w.approved))
  const here = `${location.protocol}//${location.host}`

  // The worker whose settings are open, and the form's values.
  let editing = $state<{ id: string; s: WorkerSettings } | null>(null)

  const approve = createMutation(() => ({ mutationFn: (id: string) => api.approveWorker(id) }))
  const remove = createMutation(() => ({ mutationFn: (id: string) => api.removeWorker(id), onSuccess: () => (editing = null) }))
  const configure = createMutation(() => ({
    mutationFn: (e: NonNullable<typeof editing>) => api.configureWorker(e.id, e.s),
    onSuccess: () => (editing = null),
  }))
  const error = $derived(approve.error ?? remove.error ?? workers.error)

  function edit(w: Worker) {
    configure.reset()
    editing = { id: w.id, s: $state.snapshot(w.settings) as WorkerSettings }
  }

  function removeWorker(w: Worker) {
    if (confirm(`Remove worker ${w.id}? It has to register again to come back.`)) remove.mutate(w.id)
  }

  function save(e: SubmitEvent) {
    e.preventDefault()
    if (editing) configure.mutate(editing)
  }
</script>

<div class="page-title"><h1>Workers</h1></div>
{#if error}<wa-callout variant="danger" size="s">{error.message}</wa-callout>{/if}

<wa-details summary="Add a worker" open={workers.data?.length === 0} class="add">
  <p class="quiet">
    On a machine that is to run agents: <a href="https://github.com/bitbyone/unibox" target="_blank">unibox</a> with an env
    whose kits include <code>docker.io/bitbyone/uniflow-kit</code>, a running
    <a href="https://www.superlogical.com/rex/" target="_blank">Rex</a> server, and uniflow (<code>make install</code>). Then:
  </p>
  <pre class="mono">uniworker register {here}
uniworker start</pre>
  <p class="quiet">It shows up here to be approved, with what it found on the machine; <code>uniworker check</code> says the same there.</p>
</wa-details>

{#if pending.length}
  <section class="panel pending">
    <h2>Waiting for approval</h2>
    {#each pending as w (w.id)}
      <div class="row">
        <b>{w.id}</b>
        <span class="quiet">{w.hostname} · registered <wa-relative-time date={w.registered_at} sync></wa-relative-time></span>
        <wa-badge variant={w.status.online ? 'success' : 'neutral'} appearance="outlined" pill>{w.status.online ? 'online' : 'offline'}</wa-badge>
        <span class="grow"></span>
        <wa-button size="s" variant="brand" loading={approve.isPending} onclick={() => approve.mutate(w.id)}>
          <wa-icon slot="start" name="check"></wa-icon> Approve
        </wa-button>
        <wa-button size="s" onclick={() => removeWorker(w)}><wa-icon slot="start" name="xmark"></wa-icon> Reject</wa-button>
      </div>
    {/each}
  </section>
{/if}

<div class="grid">
  {#each approved as w (w.id)}
    {@const m = w.status.metrics}
    <wa-card>
      <div slot="header" class="row">
        <b>{w.id}</b>
        <wa-badge variant={w.status.online ? 'success' : 'neutral'} appearance="outlined" pill>{w.status.online ? 'online' : 'offline'}</wa-badge>
        <span class="grow"></span>
        <wa-button size="s" appearance="plain" onclick={() => edit(w)}><wa-icon name="pen" label="Settings"></wa-icon></wa-button>
      </div>
      <div class="stack">
        <div class="quiet">
          {w.hostname} · {w.settings.runner}{w.status.version ? ` · ${w.status.version}` : ''}
          {#if w.status.last_seen} · seen <wa-relative-time date={w.status.last_seen} sync></wa-relative-time>{/if}
        </div>
        {#if w.status.online}
          <div class="metric"><span>CPU</span><wa-progress-bar value={Math.round(m.cpu_percent)}></wa-progress-bar><span class="quiet">{Math.round(m.cpu_percent)}%</span></div>
          <div class="metric"><span>Memory</span><wa-progress-bar value={pct(m.mem_used_bytes, m.mem_total_bytes)}></wa-progress-bar>
            <span class="quiet"><wa-format-bytes value={m.mem_used_bytes}></wa-format-bytes> / <wa-format-bytes value={m.mem_total_bytes}></wa-format-bytes></span></div>
          <div class="metric"><span>Disk</span><wa-progress-bar value={pct(m.disk_used_bytes, m.disk_total_bytes)}></wa-progress-bar>
            <span class="quiet"><wa-format-bytes value={m.disk_used_bytes}></wa-format-bytes> / <wa-format-bytes value={m.disk_total_bytes}></wa-format-bytes></span></div>
        {/if}
        <div>
          Slots <b>{w.status.running?.length ?? 0}</b> / {w.settings.slots} busy
          {#if w.status.running?.length}<span class="quiet">(runs {w.status.running.join(', ')})</span>{/if}
        </div>
        {#if w.status.online && w.settings.runner === 'unibox'}
          {@const mc = w.status.machine}
          <div class="quiet">unibox {mc.unibox || 'missing'} · Rex {mc.rex || 'missing'}</div>
          {#each mc.envs ?? [] as e (e.name)}
            <div class="env">
              <wa-icon name="cubes"></wa-icon> <b>{e.name}</b>
              {#if e.kit}
                <span class="quiet">{e.agents?.length ? e.agents.join(', ') : 'no sandbox yet'}</span>
              {:else}
                <wa-badge variant="warning" appearance="outlined" pill>no uniflow kit</wa-badge>
              {/if}
            </div>
          {/each}
          {#each mc.problems ?? [] as p}<wa-callout variant="warning" size="s">{p}</wa-callout>{/each}
        {/if}
      </div>
    </wa-card>
  {/each}
</div>

<wa-dialog label="Worker {editing?.id ?? ''}" open={!!editing} onwa-after-hide={onClosed(() => (editing = null))} style="--width: 44rem">
  {#if editing}
    <form class="stack" onsubmit={save}>
      <div class="cols">
        <wa-select label="Runner" value={editing.s.runner} onchange={(e: Event) => editing && (editing.s.runner = value(e) as WorkerSettings['runner'])}>
          <wa-option value="unibox">unibox: real agents</wa-option>
          <wa-option value="demo">demo: scripted, for testing</wa-option>
        </wa-select>
        <wa-input label="Slots" type="number" min="1" value={String(editing.s.slots)} oninput={(e: Event) => editing && (editing.s.slots = Number(value(e)))}></wa-input>
        <wa-input label="Heartbeat (seconds)" type="number" min="1" value={String(editing.s.heartbeat_seconds)} oninput={(e: Event) => editing && (editing.s.heartbeat_seconds = Number(value(e)))}></wa-input>
        <wa-input label="MCP listens on" value={editing.s.mcp_listen} oninput={(e: Event) => editing && (editing.s.mcp_listen = value(e))}></wa-input>
        <wa-input label="MCP URL for sandboxes" value={editing.s.mcp_public_url} oninput={(e: Event) => editing && (editing.s.mcp_public_url = value(e))}></wa-input>
        {#if editing.s.runner === 'demo'}
          <wa-input label="Demo step (ms)" type="number" min="0" value={String(editing.s.demo_step_millis)} oninput={(e: Event) => editing && (editing.s.demo_step_millis = Number(value(e)))}></wa-input>
        {/if}
      </div>
      {#if configure.error}<wa-callout variant="danger" size="s">{configure.error.message}</wa-callout>{/if}
      <div class="row">
        <wa-button variant="danger" appearance="outlined" onclick={() => { const w = approved.find((x) => x.id === editing?.id); if (w) removeWorker(w) }}>
          <wa-icon slot="start" name="trash"></wa-icon> Remove
        </wa-button>
        <span class="grow"></span>
        <wa-button onclick={() => (editing = null)}>Cancel</wa-button>
        <wa-button variant="brand" type="submit" loading={configure.isPending}>Save</wa-button>
      </div>
    </form>
  {/if}
</wa-dialog>

<style>
  .add {
    margin-bottom: var(--wa-space-m);
  }
  .pending {
    margin-bottom: var(--wa-space-m);
  }
  .grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(24rem, 100%), 1fr));
    gap: var(--wa-space-m);
  }
  .row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-xs);
  }
  .grow {
    flex: 1;
  }
  .stack {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-s);
  }
  .metric {
    text-align: left;
    display: grid;
    grid-template-columns: 4.5rem 1fr 10rem;
    align-items: center;
    gap: var(--wa-space-s);
  }
  .metric wa-progress-bar {
    --track-height: 0.4rem;
  }
  .env {
    display: flex;
    align-items: center;
    gap: var(--wa-space-2xs);
  }
  .cols {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(16rem, 100%), 1fr));
    gap: var(--wa-space-s);
  }
</style>
