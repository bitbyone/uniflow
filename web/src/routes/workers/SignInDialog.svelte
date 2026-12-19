<script lang="ts">
  // Runs an agent's sign-in on a worker: what it prints shows here, the
  // address it gives opens on this device, and the code the provider's page
  // gives goes back to it.
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { onClosed, value } from '#lib/dom.ts'

  let { target, onclose }: { target: { worker: string; env: string; agent: string } | null; onclose: () => void } = $props()

  let id = $state<string | null>(null)
  let code = $state('')

  const start = createMutation(() => ({
    mutationFn: (t: NonNullable<typeof target>) => api.startSignIn(t.worker, t.env, t.agent),
    onSuccess: (s) => (id = s.id),
  }))
  const signIn = createQuery(() => ({
    queryKey: ['sign-in', id],
    queryFn: () => api.signIn(id!),
    enabled: !!id,
    refetchInterval: (q) => (q.state.data?.done ? false : 1000),
  }))
  const send = createMutation(() => ({
    mutationFn: (text: string) => api.typeIntoSignIn(id!, text),
    onSuccess: () => (code = ''),
  }))

  // A new target starts a new sign-in.
  let started: typeof target = null
  $effect(() => {
    if (target && target !== started) {
      started = target
      id = null
      code = ''
      start.reset()
      send.reset()
      start.mutate(target)
    }
  })

  const s = $derived(signIn.data)
  const links = $derived([...new Set(s?.output.match(/https?:\/\/[^\s"'<>]+/g) ?? [])])
  let pre = $state<HTMLElement>()
  $effect(() => {
    void s?.output
    pre?.scrollTo({ top: pre.scrollHeight })
  })

  function close() {
    if (id && s && !s.done) void api.stopSignIn(id)
    started = null
    onclose()
  }

  function submit(e: SubmitEvent) {
    e.preventDefault()
    if (code.trim()) send.mutate(code.trim())
  }
</script>

<wa-dialog label={target ? `Sign ${target.agent} in on ${target.worker}` : 'Sign in'} open={!!target}
  onwa-after-hide={onClosed(close)} style="--width: 46rem">
  {#if target}
    <div class="stack">
      <p class="quiet">
        In env <b>{target.env}</b>'s sandbox. Open the address it gives, sign in, and paste the code the page shows below.
      </p>
      {#if start.error}<wa-callout variant="danger" size="s">{start.error.message}</wa-callout>{/if}
      {#if !s && !start.error}<div class="row quiet"><wa-spinner></wa-spinner> Starting the sign-in…</div>{/if}
      {#if s}
        {#each links as href (href)}
          <wa-button variant="brand" {href} target="_blank" rel="noreferrer" class="link">
            <wa-icon slot="end" name="arrow-up-right-from-square"></wa-icon> Open {new URL(href).host}
          </wa-button>
        {/each}
        <pre class="mono out" bind:this={pre}>{s.output || '…'}</pre>
        {#if s.done}
          {#if s.signed_in}
            <wa-callout variant="success" size="s"><wa-icon slot="icon" name="circle-check"></wa-icon> {target.agent} is signed in.</wa-callout>
          {:else}
            <wa-callout variant="danger" size="s">The sign-in ended without signing in{s.error ? `: ${s.error}` : '.'}</wa-callout>
          {/if}
        {:else}
          <form class="row" onsubmit={submit}>
            <wa-input class="grow" placeholder="Paste the code, then send" autocomplete="off" value={code}
              oninput={(e: Event) => (code = value(e))}></wa-input>
            <wa-button type="submit" variant="brand" loading={send.isPending} disabled={!code.trim()}>
              <wa-icon slot="start" name="paper-plane"></wa-icon> Send
            </wa-button>
          </form>
          {#if send.error}<wa-callout variant="danger" size="s">{send.error.message}</wa-callout>{/if}
        {/if}
      {/if}
      <div class="row">
        <span class="grow"></span>
        <wa-button onclick={close}>{s?.done ? 'Close' : 'Cancel'}</wa-button>
      </div>
    </div>
  {/if}
</wa-dialog>

<style>
  .stack {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-s);
  }
  .row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-xs);
  }
  .grow {
    flex: 1;
    min-width: 12rem;
  }
  .out {
    margin: 0;
    max-height: 16rem;
    overflow: auto;
    font-size: var(--wa-font-size-xs);
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    padding: var(--wa-space-s);
    background: var(--wa-color-surface-lowered);
    border-radius: var(--wa-border-radius-m);
  }
  .link {
    align-self: flex-start;
  }
  p {
    margin: 0;
  }
</style>
