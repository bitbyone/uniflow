<script lang="ts">
  // One run of a task: whose it was, how it went and what it used.
  import { pct, tokens } from '#lib/format.ts'
  import type { Run } from '#lib/types.ts'
  import State from '#lib/ui/State.svelte'

  let { run: r, picked = false, onlog }: { run: Run; picked?: boolean; onlog: () => void } = $props()

  const u = $derived(r.usage)
</script>

<li class="run" class:picked>
  <div class="row tight">
    <b class="grow cut">{r.persona} <span class="quiet num">#{r.id}</span></b>
    <State state={r.state} />
    <wa-button size="s" appearance="plain" onclick={onlog}><wa-icon name="terminal" label="Show its log"></wa-icon></wa-button>
  </div>
  <div class="quiet small">
    {r.agent}{r.model ? ` · ${r.model}` : ''} · {r.worker_id ? `${r.env} on ${r.worker_id}` : 'waiting for a worker'} ·
    <wa-relative-time date={r.started_at ?? r.created_at} sync></wa-relative-time>
  </div>
  {#if u?.turns || u?.context_size}
    <div class="quiet small num">
      {u.turns} {u.turns === 1 ? 'turn' : 'turns'}
      {#if u.input_tokens || u.output_tokens}· {tokens(u.input_tokens + u.cached_read_tokens + u.cached_write_tokens)} in, {tokens(u.output_tokens)} out{/if}
      {#if u.currency}· <wa-format-number type="currency" currency={u.currency} value={u.cost}></wa-format-number>{/if}
    </div>
    {#if u.context_size}
      <div class="context quiet tiny num">
        <wa-progress-bar class="grow" value={pct(u.context_used, u.context_size)} label="Context used"></wa-progress-bar>
        {pct(u.context_used, u.context_size)}% of {tokens(u.context_size)}
      </div>
    {/if}
  {/if}
  {#if r.attach_command}<div class="attach"><code class="grow anywhere">{r.attach_command}</code><wa-copy-button value={r.attach_command}></wa-copy-button></div>{/if}
  {#if r.error}<div class="bad small anywhere">{r.error}</div>{/if}
</li>

<style>
  .run {
    display: block;
    padding: var(--wa-space-s) var(--uf-card-pad);
    border-top: 1px solid var(--uf-line);
  }
  .row {
    flex-wrap: nowrap;
  }
  .row wa-button {
    margin-inline-end: calc(-1 * var(--uf-space-sm));
  }
  .picked b {
    color: var(--uf-active-text);
  }
  .context {
    display: flex;
    align-items: center;
    gap: var(--wa-space-s);
    margin-top: var(--wa-space-2xs);
  }
  .attach {
    display: flex;
    align-items: center;
    gap: var(--wa-space-xs);
    margin-top: var(--wa-space-2xs);
    padding-inline-start: var(--wa-space-s);
    border-radius: var(--uf-radius-control);
    background: var(--uf-sunken);
  }
</style>
