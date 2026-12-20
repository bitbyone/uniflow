<script lang="ts">
  // Plans of uniflow's configuration: those agents and people proposed,
  // and one written here, checked against uniflow as it is.
  import { goto } from '$app/navigation'
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { value } from '#lib/dom.ts'
  import { q } from '#lib/queries.ts'
  import type { PlanCheck } from '#lib/types.ts'
  import PlanChanges from './PlanChanges.svelte'

  const plans = createQuery(() => q.plans())
  const stateVariant: Record<string, string> = { proposed: 'warning', applied: 'success', rejected: 'neutral', failed: 'danger' }

  const example = `{
  "kind": "uniflow.plan/v1",
  "summary": "A project with a channel of its own",
  "concerns": [],
  "steps": [
    { "kind": "uniflow.slack-channel/v1", "name": "example", "invite": [] },
    { "kind": "uniflow.project/v1", "name": "example", "env": "personal", "slack_channel": "#example",
      "repos": [{ "url": "https://github.com/org/repo", "base_branch": "main" }], "lead": "engineer" }
  ]
}`
  let text = $state('')
  let writing = $state(false)
  let check = $state<PlanCheck | null>(null)
  let error = $state('')

  function parsed(): unknown {
    try {
      error = ''
      return JSON.parse(text)
    } catch (e) {
      error = (e as Error).message
      return null
    }
  }
  const checking = createMutation(() => ({
    mutationFn: (spec: unknown) => api.checkPlan(spec),
    onSuccess: (c) => (check = c),
    onError: (e: Error) => (error = e.message),
  }))
  const propose = createMutation(() => ({
    mutationFn: (spec: unknown) => api.proposePlan(spec),
    onSuccess: (r) => goto(`/plans/${r.plan.id}`),
    onError: (e: Error) => (error = e.message),
  }))
  async function loadState() {
    text = JSON.stringify(await api.uniflowState(), null, 2)
    check = null
  }
</script>

<div class="page-title">
  <h1>Plans</h1>
  <wa-button size="s" variant="brand" onclick={() => { writing = !writing; text ||= example }}><wa-icon slot="start" name="plus"></wa-icon> Write a plan</wa-button>
</div>
<p class="quiet intro">
  uniflow's configuration changes by plans: a <code>uniflow.plan/v1</code> spec of steps, each the state an object is to be in,
  checked against uniflow as it is and applied once you say so. The agents of a control project propose them from its Slack
  channel; <code>uniflow validate</code> and <code>uniflow apply</code> take them at a terminal.
</p>

{#if writing}
  <section class="panel stack">
    <wa-textarea class="code" rows="16" resize="vertical" spellcheck="false" value={text}
      oninput={(e: Event) => { text = value(e); check = null }}></wa-textarea>
    {#if error}<wa-callout variant="danger" size="s">{error}</wa-callout>{/if}
    {#if check}<PlanChanges {check} />{/if}
    <div class="row">
      <wa-button size="s" onclick={loadState}>Load uniflow as it is</wa-button>
      <span class="grow"></span>
      <wa-button size="s" loading={checking.isPending} onclick={() => { const s = parsed(); if (s) checking.mutate(s) }}>Check</wa-button>
      <wa-button size="s" variant="brand" loading={propose.isPending} disabled={!check || check.concerns.length > 0}
        onclick={() => { const s = parsed(); if (s) propose.mutate(s) }}>Propose</wa-button>
    </div>
  </section>
{/if}

<div class="panel">
  {#if plans.data?.length === 0}
    <p class="quiet">No plans yet.</p>
  {:else}
    <table class="dense">
      <thead><tr><th>#</th><th>Plan</th><th>By</th><th>State</th><th>When</th></tr></thead>
      <tbody>
        {#each plans.data ?? [] as p (p.id)}
          <tr>
            <td class="quiet">{p.id}</td>
            <td class="summary"><a href="/plans/{p.id}">{p.summary || 'No summary'}</a> <span class="quiet">· {p.spec.steps?.length ?? 0} steps</span></td>
            <td>{p.by}{#if p.task_id} <a class="quiet" href="/tasks/{p.task_id}">task #{p.task_id}</a>{/if}</td>
            <td><wa-badge variant={stateVariant[p.state]} appearance="outlined" pill>{p.state}</wa-badge></td>
            <td class="quiet"><wa-relative-time date={p.decided_at ?? p.created_at} sync></wa-relative-time></td>
          </tr>
        {/each}
      </tbody>
    </table>
  {/if}
</div>

<style>
  .intro {
    margin: 0 0 var(--wa-space-m);
  }
  .stack {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-s);
    margin-bottom: var(--wa-space-m);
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
  table {
    width: 100%;
  }
  .summary {
    overflow-wrap: anywhere;
  }
  .code::part(textarea) {
    font-family: var(--wa-font-family-code);
    font-size: var(--wa-font-size-s);
  }
</style>
