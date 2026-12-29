<script lang="ts">
  // A plan: what it changes, or what applying it did; applied or rejected
  // here as in its thread.
  import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { keys, q } from '#lib/queries.ts'
  import Actions from '#lib/ui/Actions.svelte'
  import Card from '#lib/ui/Card.svelte'
  import ErrorNote from '#lib/ui/ErrorNote.svelte'
  import Page from '#lib/ui/Page.svelte'
  import State from '#lib/ui/State.svelte'
  import PlanChanges from '../PlanChanges.svelte'

  let { data } = $props()
  const client = useQueryClient()
  const detail = createQuery(() => q.plan(data.id))
  const p = $derived(detail.data?.plan)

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
  <Page title={p.summary || `Plan ${p.id}`} name="Plan {p.id}" crumbs={[{ label: 'Plans', href: '/plans' }]}>
    {#snippet subtitle()}
      <State state={p.state} />
      <span>Proposed by {p.by}{#if p.thread_id} in <a href="/threads/{p.thread_id}">thread #{p.thread_id}</a>{/if}, <wa-relative-time date={p.created_at} sync></wa-relative-time>{#if p.decided_by}{' '}· {p.state} by {p.decided_by}{/if}</span>
    {/snippet}
    {#snippet actions()}
      {#if p.state === 'proposed'}
        <Actions actions={[
          { label: 'Apply', icon: 'check', brand: true, loading: decide.isPending, disabled: (detail.data?.check?.concerns.length ?? 0) > 0, onclick: () => decide.mutate('apply') },
          { label: 'Reject', icon: 'xmark', disabled: decide.isPending, onclick: () => decide.mutate('reject') },
        ]} />
      {/if}
    {/snippet}

    <ErrorNote error={decide.error} />
    <Card title={p.state === 'proposed' ? 'What it changes' : 'What it did'}>
      {#if p.state === 'proposed'}
        <PlanChanges check={detail.data?.check} />
      {:else if p.results?.length}
        <PlanChanges results={p.results} />
      {:else}
        <p class="quiet">Nothing was done.</p>
      {/if}
    </Card>
    <Card title="Spec"><pre class="wrap">{JSON.stringify(p.spec, null, 2)}</pre></Card>
  </Page>
{:else}
  <ErrorNote error={detail.error} />
{/if}
