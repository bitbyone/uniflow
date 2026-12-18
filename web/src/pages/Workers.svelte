<script lang="ts">
  import { onDestroy } from 'svelte'
  import { api } from '../lib/api'
  import { refetching } from '../lib/live.svelte'
  import { ago, bytes, pct } from '../lib/format'
  import type { Worker } from '../lib/types'

  let workers = $state<Worker[]>([])
  const stop = refetching(async () => {
    workers = (await api.workers()) ?? []
  }, (e) => e.kind === 'worker.updated')
  onDestroy(stop)
</script>

<h1>Workers</h1>
{#if workers.length === 0}
  <div class="panel muted">
    No worker has connected yet. Start one with <code>make worker</code>, or <code>uniflow-worker</code> on a machine with unibox.
  </div>
{/if}
<div class="grid">
  {#each workers as w (w.id)}
    {@const m = w.metrics}
    <div class="panel stack">
      <div class="row">
        <b>{w.id}</b>
        <span class="badge {w.online ? 's-online' : 's-offline'}">{w.online ? 'online' : 'offline'}</span>
        <span class="grow"></span>
        <span class="muted small">{w.runner} · {w.version}</span>
      </div>
      <div class="muted small">{w.hostname} · seen {ago(w.last_seen)}</div>
      {#each [['CPU', Math.round(m.cpu_percent), ''], ['Memory', pct(m.mem_used_bytes, m.mem_total_bytes), `${bytes(m.mem_used_bytes)} / ${bytes(m.mem_total_bytes)}`], ['Disk', pct(m.disk_used_bytes, m.disk_total_bytes), `${bytes(m.disk_used_bytes)} / ${bytes(m.disk_total_bytes)}`]] as [label, value, detail]}
        <div>
          <div class="row small"><span>{label}</span><span class="grow"></span><span class="muted">{detail} {value}%</span></div>
          <div class="bar"><div style="width:{value}%"></div></div>
        </div>
      {/each}
      <div class="small">
        Slots: <b>{w.running?.length ?? 0}</b> / {w.slots} busy
        {#if w.running?.length}<span class="muted">(runs {w.running.join(', ')})</span>{/if}
      </div>
      <div class="small muted">Envs: {w.envs?.join(', ') || 'any'} · Agents: {w.agents?.join(', ') || 'any'}</div>
    </div>
  {/each}
</div>

<style>
  .grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(320px, 100%), 1fr)); gap: 16px; }
  .bar { height: 6px; background: var(--panel-2); border-radius: 3px; overflow: hidden; }
  .bar div { height: 100%; background: var(--accent); }
</style>
