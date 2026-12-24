<script lang="ts">
  // Plans of uniflow's configuration: those agents and people proposed,
  // and one written here, checked against uniflow as it is.
  import { goto } from '$app/navigation'
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { value } from '#lib/dom.ts'
  import { q } from '#lib/queries.ts'
  import type { PlanCheck } from '#lib/types.ts'
  import Card from '#lib/ui/Card.svelte'
  import Empty from '#lib/ui/Empty.svelte'
  import ErrorNote from '#lib/ui/ErrorNote.svelte'
  import Page from '#lib/ui/Page.svelte'
  import State from '#lib/ui/State.svelte'
  import PlanChanges from './PlanChanges.svelte'

  const plans = createQuery(() => q.plans())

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

<Page title="Plans" subtitle="Changes to uniflow's configuration, applied once you say so">
  {#snippet actions()}
    <wa-button variant="brand" onclick={() => { writing = !writing; text ||= example }}><wa-icon slot="start" name="plus"></wa-icon> Write a plan</wa-button>
  {/snippet}

  <p class="quiet small">
    A plan is a <code>uniflow.plan/v1</code> spec of steps, each the state an object is to be in, checked against uniflow as it
    is. The agents of a control project propose them from its Slack channel; <code>uniflow validate</code> and
    <code>uniflow apply</code> take them at a terminal.
  </p>

  {#if writing}
    <Card title="New plan">
      <div class="stack">
        <wa-textarea class="code" aria-label="The plan's spec" rows="16" resize="vertical" spellcheck="false" value={text}
          oninput={(e: Event) => { text = value(e); check = null }}></wa-textarea>
        <ErrorNote {error} />
        {#if check}<PlanChanges {check} />{/if}
        <div class="row tight">
          <wa-button onclick={loadState}>Load uniflow as it is</wa-button>
          <span class="grow"></span>
          <wa-button loading={checking.isPending} onclick={() => { const s = parsed(); if (s) checking.mutate(s) }}>Check</wa-button>
          <wa-button variant="brand" loading={propose.isPending} disabled={!check || check.concerns.length > 0}
            onclick={() => { const s = parsed(); if (s) propose.mutate(s) }}>Propose</wa-button>
        </div>
      </div>
    </Card>
  {/if}

  <Card flush>
    {#if plans.data?.length === 0}
      <Empty icon="clipboard-list">No plans yet.</Empty>
    {:else}
      <ul class="list">
        {#each plans.data ?? [] as p (p.id)}
          <li>
            <span class="quiet num small">{p.id}</span>
            <span class="grow anywhere">
              <a class="name" href="/plans/{p.id}">{p.summary || 'No summary'}</a>
              <small>
                {p.spec.steps?.length ?? 0} steps · by {p.by}{#if p.task_id} in <a href="/tasks/{p.task_id}">task #{p.task_id}</a>{/if} ·
                <wa-relative-time date={p.decided_at ?? p.created_at} sync></wa-relative-time>
              </small>
            </span>
            <State state={p.state} />
          </li>
        {/each}
      </ul>
    {/if}
  </Card>
</Page>
