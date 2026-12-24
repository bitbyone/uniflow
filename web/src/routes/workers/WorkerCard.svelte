<script lang="ts">
  // A machine that runs agents: how busy it is, its envs, and what is left
  // to set up on it.
  import { pct } from '#lib/format.ts'
  import type { Gap, Worker } from '#lib/types.ts'
  import Card from '#lib/ui/Card.svelte'
  import IconButton from '#lib/ui/IconButton.svelte'
  import Meter from '#lib/ui/Meter.svelte'
  import State from '#lib/ui/State.svelte'

  let { worker: w, checking, onedit, oncheck, onact }: {
    worker: Worker
    // The env whose sign-ins are being checked.
    checking: string | null
    onedit: () => void
    oncheck: (env: string) => void
    onact: (g: Gap) => void
  } = $props()

  const m = $derived(w.status.metrics)
  const mc = $derived(w.status.machine)
  const running = $derived(w.status.running ?? [])

  const signIn = { signed_in: 'ok', signed_out: 'bad', unknown: '' } as const
  const action: Partial<Record<string, string>> = { token: 'Set token', token_failed: 'Set again', sign_in: 'Sign in', unchecked: 'Check' }
</script>

{#snippet bytes(used: number, total: number)}
  <wa-format-bytes value={used}></wa-format-bytes> / <wa-format-bytes value={total}></wa-format-bytes>
{/snippet}

<Card>
  {#snippet head()}
    <h2>{w.id}</h2>
    <State state={w.status.online ? 'online' : 'offline'} />
  {/snippet}
  {#snippet actions()}<IconButton icon="pen" label="Settings" onclick={onedit} />{/snippet}

  <div class="stack">
    <p class="quiet small">
      {w.hostname} · {w.settings.runner}{w.status.version ? ` · ${w.status.version}` : ''}
      {#if w.status.last_seen} · seen <wa-relative-time date={w.status.last_seen} sync></wa-relative-time>{/if}
    </p>
    <div class="stack tight">
      <Meter label="Slots" value={pct(running.length, w.settings.slots)}>{running.length} / {w.settings.slots} busy</Meter>
      {#if w.status.online}
        <Meter label="CPU" value={Math.round(m.cpu_percent)} />
        <Meter label="Memory" value={pct(m.mem_used_bytes, m.mem_total_bytes)}>{@render bytes(m.mem_used_bytes, m.mem_total_bytes)}</Meter>
        <Meter label="Disk" value={pct(m.disk_used_bytes, m.disk_total_bytes)}>{@render bytes(m.disk_used_bytes, m.disk_total_bytes)}</Meter>
      {/if}
    </div>

    {#if w.status.online && w.settings.runner === 'unibox'}
      <p class="quiet small">unibox {mc.unibox || 'missing'}</p>
      {#each mc.envs ?? [] as e (e.name)}
        <div class="env stack tight">
          <div class="row tight small">
            <wa-icon name="cubes"></wa-icon> <b>{e.name}</b>
            {#if !e.kit}
              <span class="tag warn">no uniflow kit</span>
            {:else if !e.sandbox}
              <span class="quiet">no sandbox yet</span>
            {:else}
              <span class="quiet">{e.running ? 'running' : 'stopped'}</span>
              <span class="grow"></span>
              <IconButton icon="rotate" label="Check the sign-ins" loading={checking === e.name} onclick={() => oncheck(e.name)} />
            {/if}
          </div>
          {#if e.kit && e.sandbox}
            <div class="row tight">
              {#each e.sign_ins ?? [] as si (si.agent)}
                <span class={['tag', signIn[si.state]]} title={si.token ? `signs in with the ${si.token} token` : si.state.replace('_', ' ')}><wa-icon name="robot"></wa-icon> {si.agent}</span>
              {/each}
              {#each e.secrets ?? [] as x (x.service)}
                <span class={['tag', x.stored ? 'ok' : x.optional ? '' : 'bad']} title={x.stored ? `kept: ${x.scope}` : 'not kept'}><wa-icon name="key"></wa-icon> {x.service}</span>
              {/each}
            </div>
          {/if}
        </div>
      {/each}

      {#if w.gaps?.length}
        <div class="gaps stack tight small">
          <b>To set up</b>
          {#each w.gaps as g, i (i)}
            {@const check = g.kind === 'unchecked'}
            <div class="row tight">
              <wa-icon class="warn" name={check ? 'circle-question' : 'triangle-exclamation'}></wa-icon>
              <span class="grow">{g.text}</span>
              {#if action[g.kind]}
                <wa-button size="s" variant={check ? 'neutral' : 'brand'} loading={check && checking === g.env} onclick={() => onact(g)}>{action[g.kind]}</wa-button>
              {/if}
            </div>
          {/each}
        </div>
      {:else if mc.unibox}
        <div class="ok small"><wa-icon name="circle-check"></wa-icon> Ready: nothing to set up.</div>
      {/if}
    {/if}
  </div>
</Card>

<style>
  .env {
    padding-top: var(--wa-space-xs);
    border-top: 1px solid var(--uf-line);
  }
  .gaps {
    padding: var(--uf-card-pad);
    border-radius: var(--uf-radius-control);
    background: var(--uf-waiting-fill);
  }
</style>
