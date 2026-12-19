<script lang="ts">
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { onClosed, value } from '#lib/dom.ts'
  import { pct } from '#lib/format.ts'
  import { q } from '#lib/queries.ts'
  import type { Gap, MachineSecret, Token, Worker, WorkerSettings } from '#lib/types.ts'
  import SignInDialog from './SignInDialog.svelte'
  import TokenDialog from './TokenDialog.svelte'

  const workers = createQuery(() => q.workers())
  const tokens = createQuery(() => q.tokens())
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
  // Setting the machines up: the token or sign-in being set, and what the
  // machines say of the tokens their envs need.
  let tokenTarget = $state<{ service: string; env: string } | null>(null)
  let signInTarget = $state<{ worker: string; env: string; agent: string } | null>(null)
  const envs = $derived([...new Set(approved.flatMap((w) => (w.status.machine.envs ?? []).filter((e) => e.kit).map((e) => e.name)))].sort())
  const known = $derived(
    Object.fromEntries(
      approved.flatMap((w) => (w.status.machine.envs ?? []).flatMap((e) => e.secrets ?? [])).map((x) => [x.service, x]),
    ) as Record<string, MachineSecret>,
  )
  const check = createMutation(() => ({ mutationFn: (v: { worker: string; env: string }) => api.checkSignIns(v.worker, v.env) }))
  const dropToken = createMutation(() => ({ mutationFn: (t: Token) => api.removeToken(t.service, t.env) }))
  const error = $derived(approve.error ?? remove.error ?? workers.error ?? check.error ?? dropToken.error ?? tokens.error)

  function removeToken(t: Token) {
    if (confirm(`Forget the ${t.service} token? Each worker takes it out of its keychain.`)) dropToken.mutate(t)
  }

  const tokenState = { kept: 'success', sending: 'brand', failed: 'danger', offline: 'neutral' } as const
  const signInState = { signed_in: 'success', signed_out: 'danger', unknown: 'neutral' } as const

  function act(w: Worker, g: Gap) {
    switch (g.kind) {
      case 'token':
      case 'token_failed':
        tokenTarget = { service: g.subject ?? '', env: g.env ?? '' }
        break
      case 'sign_in':
        signInTarget = { worker: w.id, env: g.env ?? '', agent: g.subject ?? '' }
        break
      case 'unchecked':
        check.mutate({ worker: w.id, env: g.env ?? '' })
        break
    }
  }
  const action = { token: 'Set token', token_failed: 'Set again', sign_in: 'Sign in', unchecked: 'Check' } as Record<string, string>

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
    whose kits include <code>docker.io/bitbyone/uniflow-kit</code>, and uniflow (<code>make install</code>). Then:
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

<section class="panel tokens">
  <div class="row">
    <h2>Tokens</h2>
    <span class="grow"></span>
    <wa-button size="s" onclick={() => (tokenTarget = { service: '', env: '' })}><wa-icon slot="start" name="plus"></wa-icon> Token</wa-button>
  </div>
  <p class="quiet">Handed to every worker whose machine has the env, which keeps it in its keychain.</p>
  {#each tokens.data ?? [] as t (t.service + '@' + t.env)}
    <div class="token">
      <b>{t.service}</b>
      <span class="quiet">{t.env ? `env ${t.env}` : 'every env'} · set <wa-relative-time date={t.updated_at} sync></wa-relative-time></span>
      <span class="chips">
        {#each t.workers as at (at.worker_id)}
          <wa-badge variant={tokenState[at.state]} appearance="outlined" pill title={at.error ?? at.state}>{at.worker_id}: {at.state}</wa-badge>
        {/each}
      </span>
      <span class="grow"></span>
      <wa-button size="s" appearance="plain" onclick={() => (tokenTarget = { service: t.service, env: t.env })}><wa-icon name="pen" label="Replace"></wa-icon></wa-button>
      <wa-button size="s" appearance="plain" onclick={() => removeToken(t)}><wa-icon name="trash" label="Forget"></wa-icon></wa-button>
    </div>
  {:else}
    <p class="quiet">None yet: each machine uses what it keeps itself.</p>
  {/each}
</section>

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
          <div class="quiet">unibox {mc.unibox || 'missing'}</div>
          {#each mc.envs ?? [] as e (e.name)}
            <div class="env">
              <div class="row">
                <wa-icon name="cubes"></wa-icon> <b>{e.name}</b>
                {#if !e.kit}
                  <wa-badge variant="warning" appearance="outlined" pill>no uniflow kit</wa-badge>
                {:else if !e.sandbox}
                  <span class="quiet">no sandbox yet</span>
                {:else}
                  <span class="quiet">{e.running ? 'running' : 'stopped'}</span>
                  <span class="grow"></span>
                  <wa-button size="s" appearance="plain" loading={check.isPending && check.variables?.env === e.name}
                    onclick={() => check.mutate({ worker: w.id, env: e.name })}>
                    <wa-icon name="rotate" label="Check the sign-ins"></wa-icon>
                  </wa-button>
                {/if}
              </div>
              {#if e.kit && e.sandbox}
                <div class="chips">
                  {#each e.sign_ins ?? [] as si (si.agent)}
                    <wa-badge variant={signInState[si.state]} appearance="outlined" pill
                      title={si.token ? `signs in with the ${si.token} token` : si.state.replace('_', ' ')}>
                      <wa-icon name="robot"></wa-icon> {si.agent}
                    </wa-badge>
                  {/each}
                  {#each e.secrets ?? [] as x (x.service)}
                    <wa-badge variant={x.stored ? 'success' : x.optional ? 'neutral' : 'danger'} appearance="outlined" pill
                      title={x.stored ? `kept: ${x.scope}` : 'not kept'}>
                      <wa-icon name="key"></wa-icon> {x.service}
                    </wa-badge>
                  {/each}
                </div>
              {/if}
            </div>
          {/each}
          {#if w.gaps?.length}
            <div class="gaps">
              <b>To set up</b>
              {#each w.gaps as g, i (i)}
                <div class="gap">
                  <wa-icon name={g.kind === 'unchecked' ? 'circle-question' : 'triangle-exclamation'}></wa-icon>
                  <span class="grow">{g.text}</span>
                  {#if action[g.kind]}
                    <wa-button size="s" variant={g.kind === 'unchecked' ? 'neutral' : 'brand'} appearance="outlined"
                      loading={g.kind === 'unchecked' && check.isPending && check.variables?.env === g.env}
                      onclick={() => act(w, g)}>{action[g.kind]}</wa-button>
                  {/if}
                </div>
              {/each}
            </div>
          {:else if mc.unibox}
            <div class="ready"><wa-icon name="circle-check"></wa-icon> Ready: nothing to set up.</div>
          {/if}
        {/if}
      </div>
    </wa-card>
  {/each}
</div>

<TokenDialog target={tokenTarget} {envs} {known} onclose={() => (tokenTarget = null)} />
<SignInDialog target={signInTarget} onclose={() => (signInTarget = null)} />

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
    flex-direction: column;
    gap: var(--wa-space-2xs);
  }
  .chips {
    display: flex;
    flex-wrap: wrap;
    gap: var(--wa-space-2xs);
  }
  .tokens {
    margin-bottom: var(--wa-space-m);
  }
  .tokens h2,
  .tokens p {
    margin: 0;
  }
  .token {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-xs);
    padding: var(--wa-space-2xs) 0;
    border-top: var(--wa-border-width-s) solid var(--wa-color-surface-border);
  }
  .gaps {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-2xs);
    padding: var(--wa-space-s);
    border-radius: var(--wa-border-radius-m);
    background: var(--wa-color-warning-fill-quiet);
  }
  .gap {
    display: flex;
    align-items: center;
    gap: var(--wa-space-xs);
  }
  .gap wa-icon {
    color: var(--wa-color-warning-on-quiet);
    flex: none;
  }
  .ready {
    color: var(--wa-color-success-on-quiet);
  }
  .cols {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(16rem, 100%), 1fr));
    gap: var(--wa-space-s);
  }
</style>
