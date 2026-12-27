<script lang="ts">
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { value } from '#lib/dom.ts'
  import { envNames } from '#lib/project.ts'
  import { q } from '#lib/queries.ts'
  import type { Gap, MachineSecret, Token, Worker, WorkerSettings } from '#lib/types.ts'
  import { confirmed } from '#lib/ui/confirm.svelte.ts'
  import Card from '#lib/ui/Card.svelte'
  import Dialog from '#lib/ui/Dialog.svelte'
  import ErrorNote from '#lib/ui/ErrorNote.svelte'
  import IconButton from '#lib/ui/IconButton.svelte'
  import Page from '#lib/ui/Page.svelte'
  import State from '#lib/ui/State.svelte'
  import SignInDialog from './SignInDialog.svelte'
  import TokenDialog from './TokenDialog.svelte'
  import WorkerCard from './WorkerCard.svelte'

  const workers = createQuery(() => q.workers())
  const tokens = createQuery(() => q.tokens())
  const pending = $derived((workers.data ?? []).filter((w) => !w.approved))
  const approved = $derived((workers.data ?? []).filter((w) => w.approved))
  const here = `${location.protocol}//${location.host}`

  // The worker whose settings are open, and the form's values.
  let editing = $state<{ id: string; s: WorkerSettings } | null>(null)
  let open = $state(false)

  const approve = createMutation(() => ({ mutationFn: (id: string) => api.approveWorker(id) }))
  const remove = createMutation(() => ({ mutationFn: (id: string) => api.removeWorker(id), onSuccess: () => (open = false) }))
  const configure = createMutation(() => ({
    mutationFn: (e: NonNullable<typeof editing>) => api.configureWorker(e.id, e.s),
    onSuccess: () => (open = false),
  }))
  // Setting the machines up: the token or sign-in being set, and what the
  // machines say of the tokens their envs need.
  let tokenTarget = $state<{ service: string; env: string } | null>(null)
  let signInTarget = $state<{ worker: string; env: string; agent: string } | null>(null)
  const envs = $derived(envNames(workers.data ?? []))
  const known = $derived(
    Object.fromEntries(
      approved.flatMap((w) => (w.status.machine.envs ?? []).flatMap((e) => e.secrets ?? [])).map((x) => [x.service, x]),
    ) as Record<string, MachineSecret>,
  )
  const check = createMutation(() => ({ mutationFn: (v: { worker: string; env: string }) => api.checkSignIns(v.worker, v.env) }))
  const dropToken = createMutation(() => ({ mutationFn: (t: Token) => api.removeToken(t.service, t.env) }))
  const error = $derived(approve.error ?? remove.error ?? workers.error ?? check.error ?? dropToken.error ?? tokens.error)

  async function removeToken(t: Token) {
    if (await confirmed({ title: `Forget the ${t.service} token?`, lines: ['Each worker takes it out of its keychain.'], label: 'Forget it', danger: true })) dropToken.mutate(t)
  }

  const tokenState = { kept: 'done', sending: 'active', failed: 'failed', offline: 'idle' } as const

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

  function edit(w: Worker) {
    configure.reset()
    editing = { id: w.id, s: $state.snapshot(w.settings) as WorkerSettings }
    open = true
  }

  async function removeWorker(w: Worker) {
    if (await confirmed({ title: `Remove worker ${w.id}?`, lines: ['It has to register again to come back.'], label: 'Remove', danger: true })) remove.mutate(w.id)
  }
</script>

<Page title="Workers" subtitle="The machines that run agents">
  <ErrorNote {error} />

  {#if pending.length}
    <Card title="Waiting for approval" flush>
      <ul class="list">
        {#each pending as w (w.id)}
          <li>
            <span class="grow"><b>{w.id}</b><small>{w.hostname} · registered <wa-relative-time date={w.registered_at} sync></wa-relative-time></small></span>
            <State state={w.status.online ? 'online' : 'offline'} />
            <wa-button size="s" onclick={() => removeWorker(w)}>Reject</wa-button>
            <wa-button size="s" variant="brand" loading={approve.isPending && approve.variables === w.id} onclick={() => approve.mutate(w.id)}>Approve</wa-button>
          </li>
        {/each}
      </ul>
    </Card>
  {/if}

  <div class="cards wide">
    {#each approved as w (w.id)}
      <WorkerCard worker={w} checking={check.isPending && check.variables?.worker === w.id ? check.variables.env : null}
        onedit={() => edit(w)} oncheck={(env) => check.mutate({ worker: w.id, env })} onact={(g) => act(w, g)} />
    {/each}

    <Card title="Tokens" flush>
      {#snippet actions()}<wa-button size="s" onclick={() => (tokenTarget = { service: '', env: '' })}><wa-icon slot="start" name="plus"></wa-icon> Token</wa-button>{/snippet}
      <p class="quiet small inset">
        Handed to every worker whose machine has the env, which keeps it in its keychain.
        {#if tokens.data?.length === 0}None yet: each machine uses what it keeps itself.{/if}
      </p>
      <ul class="list">
        {#each tokens.data ?? [] as t (t.service + '@' + t.env)}
          <li>
            <span class="grow"><b>{t.service}</b><small>{t.env ? `env ${t.env}` : 'every env'} · set <wa-relative-time date={t.updated_at} sync></wa-relative-time></small></span>
            {#each t.workers as at (at.worker_id)}<State tone={tokenState[at.state]} label="{at.worker_id}: {at.state}" title={at.error ?? at.state} />{/each}
            <span class="row tight">
              <IconButton icon="pen" label="Replace" onclick={() => (tokenTarget = { service: t.service, env: t.env })} />
              <IconButton icon="trash" label="Forget" onclick={() => removeToken(t)} />
            </span>
          </li>
        {/each}
      </ul>
    </Card>
  </div>

  {#if workers.data}
    <wa-details summary="Add a worker" open={workers.data.length === 0}>
      <div class="stack tight small">
        <p>
          On a machine that is to run agents: <a href="https://github.com/bitbyone/unibox" target="_blank">unibox</a> with an env
          whose kits include <code>docker.io/bitbyone/uniflow-kit</code>, and uniflow (<code>make install</code>). Then:
        </p>
        <pre>uniworker register {here}
uniworker start</pre>
        <p class="quiet">It shows up here to be approved, with what it found on the machine; <code>uniworker check</code> says the same there.</p>
      </div>
    </wa-details>
  {/if}
</Page>

{#if tokenTarget}<TokenDialog target={tokenTarget} {envs} {known} onclose={() => (tokenTarget = null)} />{/if}
{#if signInTarget}<SignInDialog target={signInTarget} onclose={() => (signInTarget = null)} />{/if}

{#if editing}
  <Dialog title="Worker {editing.id}" size="l" bind:open onclose={() => (editing = null)} onsubmit={() => editing && configure.mutate(editing)} busy={configure.isPending} error={configure.error}>
    <div class="fields">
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
    {#snippet actions()}
      <wa-button variant="danger" appearance="plain" onclick={() => { const w = approved.find((x) => x.id === editing?.id); if (w) removeWorker(w) }}>
        <wa-icon slot="start" name="trash"></wa-icon> Remove
      </wa-button>
    {/snippet}
  </Dialog>
{/if}
