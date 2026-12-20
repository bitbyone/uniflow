<script lang="ts">
  // What a plan changes, step by step, or what applying it did.
  import type { Plan, PlanCheck } from '#lib/types.ts'

  let { check, results }: { check?: PlanCheck; results?: Plan['results'] } = $props()

  const word: Record<string, string> = { add: 'add', change: 'change', none: 'as it is', do: 'do' }
  const kind = (k: string) => k.replace(/^uniflow\./, '').replace(/\/v1$/, '')
</script>

{#if check}
  <ol class="changes">
    {#each check.changes as c (c.step)}
      <li>
        <span class="action {c.action}">{word[c.action] ?? c.action}</span>
        <span class="quiet">{kind(c.kind)}</span>
        <b>{c.name}</b>
        {#if c.fields?.length}
          <ul class="fields">
            {#each c.fields as f (f.name)}
              <li><span class="quiet">{f.name}</span> {#if f.from}<s>{f.from}</s> → {/if}<code>{f.to || '—'}</code></li>
            {/each}
          </ul>
        {/if}
      </li>
    {/each}
  </ol>
  {#if check.concerns.length}
    <wa-callout variant="warning" size="s">
      <wa-icon slot="icon" name="triangle-exclamation"></wa-icon>
      <ul class="concerns">{#each check.concerns as c (c)}<li>{c}</li>{/each}</ul>
    </wa-callout>
  {/if}
{:else if results}
  <ol class="changes">
    {#each results as r (r.step)}
      <li>
        <wa-icon name={r.error ? 'triangle-exclamation' : 'circle-check'} class={r.error ? 'bad' : 'good'} label={r.error ? 'Failed' : 'Done'}></wa-icon>
        <span class="action {r.action}">{word[r.action] ?? r.action}</span>
        <span class="quiet">{kind(r.kind)}</span>
        <b>{r.name}</b>
        {#if r.id}<span class="quiet">({r.id})</span>{/if}
        {#if r.error}<div class="error">{r.error}</div>{/if}
      </li>
    {/each}
  </ol>
{/if}

<style>
  .changes {
    margin: 0;
    padding-left: var(--wa-space-l);
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-xs);
  }
  .action {
    font-weight: var(--wa-font-weight-semibold);
    text-transform: uppercase;
    font-size: var(--wa-font-size-xs);
    letter-spacing: 0.04em;
    padding: 1px 6px;
    border-radius: var(--wa-border-radius-s);
    border: 1px solid var(--wa-color-surface-border);
  }
  .action.add {
    color: var(--wa-color-success-on-quiet);
    border-color: var(--wa-color-success-border-normal);
  }
  .action.change {
    color: var(--wa-color-warning-on-quiet);
    border-color: var(--wa-color-warning-border-normal);
  }
  .action.do {
    color: var(--wa-color-brand-on-quiet);
    border-color: var(--wa-color-brand-border-normal);
  }
  .fields {
    margin: var(--wa-space-3xs) 0 0;
    padding-left: var(--wa-space-m);
    font-size: var(--wa-font-size-s);
    list-style: none;
  }
  .fields code {
    overflow-wrap: anywhere;
  }
  .concerns {
    margin: 0;
    padding-left: var(--wa-space-m);
  }
  .good {
    color: var(--wa-color-success-on-quiet);
  }
  .bad,
  .error {
    color: var(--wa-color-danger-on-quiet);
  }
  .error {
    font-size: var(--wa-font-size-s);
  }
</style>
