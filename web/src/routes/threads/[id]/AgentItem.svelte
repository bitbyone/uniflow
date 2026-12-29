<script lang="ts">
  // An agent of a thread: how it stands and what it cost. It starts anew
  // each time it is needed again; opened, it says what came of each start.
  import { money, pct } from '#lib/format.ts'
  import type { AtWork as Work, Persona, Run } from '#lib/types.ts'
  import AtWork from '#lib/ui/AtWork.svelte'
  import Avatar from '#lib/ui/Avatar.svelte'
  import IconButton from '#lib/ui/IconButton.svelte'
  import State from '#lib/ui/State.svelte'

  let { runs, persona, now, lead = false, asks = false, picked = 0, onlog }: {
    // Its starts, the latest first.
    runs: Run[]
    persona?: Persona
    // What it does now, while it is at work.
    now?: Work
    lead?: boolean
    // It waits for the person's answer.
    asks?: boolean
    // The start whose log is shown.
    picked?: number
    onlog: (run: number) => void
  } = $props()

  let open = $state(false)
  const last = $derived(runs[0])
  const working = $derived(last.state === 'running')
  // At work it says itself what it does; until then this does.
  const starts = $derived(!asks && now && (now.lost || now.state !== 'running' || (now.step && now.step !== 'work')) ? now : undefined)
  const cost = $derived(runs.reduce((n, r) => n + (r.usage?.cost ?? 0), 0))
  const currency = $derived(runs.find((r) => r.usage?.currency)?.usage.currency)
  // Worth a word only once it is about to run out.
  const full = $derived(working ? pct(last.usage?.context_used ?? 0, last.usage?.context_size ?? 0) : 0)
</script>

<li class="agent">
  <button type="button" class="head" aria-expanded={open} onclick={() => (open = !open)}>
    <Avatar small icon={persona?.icon} face={persona?.face} />
    <span class="grow who">
      <span class="name"><b class="cut">{persona?.display_name ?? last.persona}</b>{#if lead}<span class="tag">lead</span>{/if}</span>
      <span class="quiet small cut">
        {last.model || last.agent}{#if cost}{' '}· {money(cost, currency)}{/if} · {#if last.worker_id}<wa-relative-time date={last.started_at ?? last.created_at} sync></wa-relative-time>{:else}waiting for a worker{/if}
      </span>
    </span>
    {#if starts?.lost}<State tone="waiting" label="Out of reach" />
    {:else if starts && starts.state !== 'queued'}<State tone="active" label="Starting" />
    {:else}<State state={asks ? 'WAITING_HUMAN' : last.state} />{/if}
    <wa-icon name={open ? 'chevron-up' : 'chevron-down'} class="quiet"></wa-icon>
  </button>
  {#if starts}<div class="now"><AtWork work={starts} /></div>{/if}
  {#if last.error}<p class="bad small anywhere">{last.error}</p>{/if}
  {#if full >= 70}<p class="quiet small">Its memory is {full}% full.</p>{/if}

  {#if open}
    <div class="starts">
      {#if working && last.attach_command}
        <div class="attach"><code class="grow anywhere">{last.attach_command}</code><wa-copy-button value={last.attach_command}></wa-copy-button></div>
      {/if}
      {#if runs.length > 1}<p class="quiet small">Started {runs.length} times</p>{/if}
      <ol class="plain">
        {#each runs as r (r.id)}
          <li class={{ picked: r.id === picked }}>
            <span class="grow">
              <span class="said small">{r.summary || r.error || (r.state === 'running' ? 'At work now' : r.state === 'stopped' ? 'Stopped' : r.state === 'finished' ? 'Finished' : 'Yet to start')}</span>
              <span class="quiet tiny"><wa-relative-time date={r.started_at ?? r.created_at} sync></wa-relative-time>{#if r.usage?.cost}{' '}· {money(r.usage.cost, r.usage.currency)}{/if}{#if r.worker_id}{' '}· {r.env} on {r.worker_id}{/if}</span>
            </span>
            <IconButton icon="terminal" label="Show its log" onclick={() => onlog(r.id)} />
          </li>
        {/each}
      </ol>
    </div>
  {/if}
</li>

<style>
  .agent {
    border-top: 1px solid var(--uf-line);
  }
  .now {
    padding: 0 var(--uf-card-pad) var(--wa-space-s);
  }
  .agent > p {
    margin: 0;
    padding: 0 var(--uf-card-pad) var(--uf-space-sm);
  }
  .head {
    display: flex;
    align-items: center;
    gap: var(--uf-space-sm);
    width: 100%;
    height: auto;
    margin: 0;
    padding: var(--wa-space-s) var(--uf-card-pad);
    border: none;
    border-radius: 0;
    background: none;
    color: inherit;
    font: inherit;
    text-align: start;
    white-space: normal;
    cursor: pointer;
  }
  .head:hover {
    background: var(--uf-hover);
  }
  .head > wa-icon {
    flex: none;
    font-size: var(--uf-icon-s);
  }
  .who,
  .grow {
    display: grid;
    min-width: 0;
  }
  .name {
    display: flex;
    align-items: center;
    gap: var(--uf-space-sm);
    min-width: 0;
  }
  .name b {
    font-weight: var(--wa-font-weight-semibold);
  }
  .starts {
    padding: var(--wa-space-xs) var(--uf-card-pad) var(--wa-space-s);
  }
  .starts > p {
    margin: 0;
  }
  .starts li {
    display: flex;
    align-items: start;
    gap: var(--uf-space-sm);
    padding: var(--wa-space-xs) 0;
  }
  .said {
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
    overflow-wrap: anywhere;
  }
  .picked .said {
    color: var(--uf-active-text);
  }
  .attach {
    display: flex;
    align-items: center;
    gap: var(--wa-space-xs);
    margin-bottom: var(--wa-space-xs);
    padding-inline-start: var(--wa-space-s);
    border-radius: var(--uf-radius-control);
    background: var(--uf-sunken);
  }
  .attach code {
    padding: 0;
    background: none;
  }
</style>
