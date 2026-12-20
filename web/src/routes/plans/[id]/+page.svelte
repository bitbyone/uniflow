<script lang="ts">
  // A plan: what it changes, or what applying it did; applied or rejected
  // here as in its thread.
  import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { keys, q } from '#lib/queries.ts'
  import PlanChanges from '../PlanChanges.svelte'

  let { data } = $props()
  const client = useQueryClient()
  const detail = createQuery(() => q.plan(data.id))
  const p = $derived(detail.data?.plan)
  const stateVariant: Record<string, string> = { proposed: 'warning', applied: 'success', rejected: 'neutral', failed: 'danger' }

  const decide = createMutation(() => ({
    mutationFn: (how: 'apply' | 'reject') => (how === 'apply' ? api.applyPlan(data.id) : api.rejectPlan(data.id)),
    onSettled: () => {
      // An agent's plan is applied after its question is answered.
      setTimeout(() => void client.invalidateQueries({ queryKey: keys.plan(data.id) }), 1500)
      void client.invalidateQueries({ queryKey: keys.plan(data.id) })
    },
  }))
</script>

{#if p}
  <div class="page-title">
    <wa-button size="s" appearance="plain" href="/plans"><wa-icon name="arrow-left" label="Plans"></wa-icon></wa-button>
    <h1>Plan {p.id}</h1>
    <wa-badge variant={stateVariant[p.state]} appearance="outlined" pill>{p.state}</wa-badge>
  </div>
  <p class="summary">{p.summary}</p>
  <p class="quiet">
    Proposed by {p.by}{#if p.task_id} in <a href="/tasks/{p.task_id}">task #{p.task_id}</a>{/if}, <wa-relative-time date={p.created_at} sync></wa-relative-time>
    {#if p.decided_by}· {p.state} by {p.decided_by}{/if}
  </p>

  <section class="panel">
    <h2>{p.state === 'proposed' ? 'What it changes' : 'What it did'}</h2>
    {#if p.state === 'proposed'}
      <PlanChanges check={detail.data?.check} />
      <div class="row">
        <span class="grow"></span>
        <wa-button size="s" loading={decide.isPending && decide.variables === 'reject'} onclick={() => decide.mutate('reject')}>Reject</wa-button>
        <wa-button size="s" variant="brand" loading={decide.isPending && decide.variables === 'apply'}
          disabled={(detail.data?.check?.concerns.length ?? 0) > 0} onclick={() => decide.mutate('apply')}>Apply</wa-button>
      </div>
    {:else if p.results?.length}
      <PlanChanges results={p.results} />
    {:else}
      <p class="quiet">Nothing was done.</p>
    {/if}
    {#if decide.error}<wa-callout variant="danger" size="s">{decide.error.message}</wa-callout>{/if}
  </section>

  <section class="panel">
    <h2>Spec</h2>
    <pre class="mono">{JSON.stringify(p.spec, null, 2)}</pre>
  </section>
{:else if detail.error}
  <wa-callout variant="danger">{detail.error.message}</wa-callout>
{/if}

<style>
  .summary {
    font-size: var(--wa-font-size-l);
    margin: 0 0 var(--wa-space-2xs);
  }
  section {
    margin-top: var(--wa-space-m);
  }
  h2 {
    margin: 0 0 var(--wa-space-s);
    font-size: var(--wa-font-size-m);
  }
  .row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-xs);
    margin-top: var(--wa-space-s);
  }
  .grow {
    flex: 1;
  }
  pre {
    margin: 0;
    max-height: 30rem;
    overflow: auto;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    font-size: var(--wa-font-size-xs);
    padding: var(--wa-space-s);
    background: var(--wa-color-surface-lowered);
    border-radius: var(--wa-border-radius-m);
  }
</style>
