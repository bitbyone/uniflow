<script lang="ts">
  // What a plan changes, step by step, or what applying it did.
  import type { Plan, PlanCheck } from '#lib/types.ts'

  let { check, results }: { check?: PlanCheck; results?: Plan['results'] } = $props()

  const word: Record<string, string> = { add: 'add', change: 'change', none: 'as it is', do: 'do' }
  const tone: Record<string, string> = { add: 'ok', change: 'warn', do: 'brand' }
  const kind = (k: string) => k.replace(/^uniflow\./, '').replace(/\/v1$/, '')
</script>

{#snippet what(action: string, k: string, name: string)}
  <span class={['tag', tone[action]]}>{word[action] ?? action}</span>
  <span class="quiet">{kind(k)}</span>
  <b class="anywhere">{name}</b>
{/snippet}

{#if check}
  <div class="stack">
    <ol class="plain stack tight small">
      {#each check.changes as c (c.step)}
        <li>
          <div class="row tight">{@render what(c.action, c.kind, c.name)}</div>
          {#if c.fields?.length}
            <ul class="plain changed">
              {#each c.fields as f (f.name)}
                <li class="anywhere"><span class="quiet">{f.name}</span> {#if f.from}<s>{f.from}</s> → {/if}<code>{f.to || '—'}</code></li>
              {/each}
            </ul>
          {/if}
        </li>
      {/each}
    </ol>
    {#if check.concerns.length}
      <wa-callout variant="warning" size="s">
        <wa-icon slot="icon" name="triangle-exclamation"></wa-icon>
        <ul class="plain">{#each check.concerns as c (c)}<li>{c}</li>{/each}</ul>
      </wa-callout>
    {/if}
  </div>
{:else if results}
  <ol class="plain stack tight small">
    {#each results as r (r.step)}
      <li>
        <div class="row tight">
          <wa-icon name={r.error ? 'triangle-exclamation' : 'circle-check'} class={r.error ? 'bad' : 'ok'} label={r.error ? 'Failed' : 'Done'}></wa-icon>
          {@render what(r.action, r.kind, r.name)}
          {#if r.id && !r.kind.startsWith('uniflow.slack-channel/')}<span class="quiet">({r.id})</span>{/if}
        </div>
        {#if r.error}<div class="bad anywhere">{r.error}</div>{/if}
      </li>
    {/each}
  </ol>
{/if}

<style>
  .changed {
    margin-top: var(--wa-space-2xs);
    padding-inline-start: var(--wa-space-m);
    border-inline-start: 2px solid var(--uf-line);
  }
</style>
