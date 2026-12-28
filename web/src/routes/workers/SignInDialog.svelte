<script lang="ts">
  // Runs an agent's sign-in on a worker: what it prints shows here, the
  // address it gives opens on this device, and the code the provider's page
  // gives goes back to it.
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { onMount } from 'svelte'
  import { api } from '#lib/api.ts'
  import { value } from '#lib/dom.ts'
  import Dialog from '#lib/ui/Dialog.svelte'
  import ErrorNote from '#lib/ui/ErrorNote.svelte'

  let { target, onclose }: { target: { worker: string; env: string; agent: string }; onclose: () => void } = $props()

  let open = $state(true)
  let id = $state<string | null>(null)
  let code = $state('')

  const start = createMutation(() => ({
    mutationFn: () => api.startSignIn(target.worker, target.env, target.agent),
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

  onMount(() => start.mutate())

  const s = $derived(signIn.data)
  // The agent takes a while to say its first word, the sandbox may have to
  // start: what is to come has its place meanwhile.
  const said = $derived(!!s?.output.trim())
  const links = $derived([...new Set(s?.output.match(/https?:\/\/[^\s"'<>]+/g) ?? [])])
  let pre = $state<HTMLElement>()
  $effect(() => {
    void s?.output
    pre?.scrollTo({ top: pre.scrollHeight })
  })

  function close() {
    if (id && s && !s.done) void api.stopSignIn(id)
    onclose()
  }

  function submit(e: SubmitEvent) {
    e.preventDefault()
    if (code.trim()) send.mutate(code.trim())
  }
</script>

<Dialog title="Sign {target.agent} in on {target.worker}" size="l" bind:open onclose={close}>
  <p class="quiet small">
    In env <b>{target.env}</b>'s sandbox. Open the address it gives, sign in, and paste the code the page shows below.
  </p>
  <ErrorNote error={start.error ?? signIn.error} />
  {#if !start.error}
    {#each links as href (href)}
      <div>
        <wa-button variant="brand" {href} target="_blank" rel="noreferrer">
          <wa-icon slot="end" name="arrow-up-right-from-square"></wa-icon> Open {new URL(href).host}
        </wa-button>
      </div>
    {:else}
      {#if !s?.done}<div><wa-button variant="brand" loading disabled>Open the address</wa-button></div>{/if}
    {/each}
    {#if said || !s?.done}
      <pre class="wrap" bind:this={pre} aria-busy={!said}>{#if said}{s?.output.trimStart()}{:else}<span class="coming"
            ><span class="quiet">Starting {target.agent} in the sandbox…</span><wa-skeleton effect="sheen"></wa-skeleton><wa-skeleton effect="sheen"></wa-skeleton><wa-skeleton effect="sheen"></wa-skeleton></span
          >{/if}</pre>
    {/if}
    {#if s?.done}
      {#if s.signed_in}
        <wa-callout variant="success" size="s"><wa-icon slot="icon" name="circle-check"></wa-icon> {target.agent} is signed in.</wa-callout>
      {:else}
        <ErrorNote error="The sign-in ended without signing in{s.error ? `: ${s.error}` : '.'}" />
      {/if}
    {:else}
      <form class="row tight" onsubmit={submit}>
        <wa-input class="grow" aria-label="Code" placeholder="Paste the code, then send" autocomplete="off" value={code} disabled={!said}
          oninput={(e: Event) => (code = value(e))}></wa-input>
        <wa-button type="submit" variant="brand" loading={send.isPending} disabled={!code.trim()}>
          <wa-icon slot="start" name="paper-plane"></wa-icon> Send
        </wa-button>
      </form>
      <ErrorNote error={send.error} />
    {/if}
  {/if}
  <div class="row tight">
    <span class="grow"></span>
    <wa-button onclick={() => (open = false)}>{s?.done ? 'Close' : 'Cancel'}</wa-button>
  </div>
</Dialog>

<style>
  pre {
    min-height: 9rem;
    max-height: 16rem;
    overflow: auto;
  }
  .coming {
    display: grid;
    gap: var(--wa-space-s);
  }
  .coming wa-skeleton:nth-of-type(2) {
    width: 85%;
  }
  .coming wa-skeleton:last-child {
    width: 55%;
  }
</style>
