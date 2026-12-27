<script lang="ts">
  // Who may apply a plan from Slack: those ticked, or anyone in the
  // channel while no one is.
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { checked } from '#lib/dom.ts'
  import { keys, q, queryClient } from '#lib/queries.ts'
  import type { Approver } from '#lib/types.ts'
  import Card from '#lib/ui/Card.svelte'
  import ErrorNote from '#lib/ui/ErrorNote.svelte'

  const approvers = createQuery(() => q.approvers())
  const named = $derived(approvers.data?.approvers ?? [])
  // Those in Slack, and anyone named whom Slack does not list now.
  const people = $derived([...(approvers.data?.people ?? []), ...named.filter((a) => !approvers.data?.people.some((p) => p.slack_user === a.slack_user))])
  const may = (p: Approver) => named.some((a) => a.slack_user === p.slack_user)

  const save = createMutation(() => ({
    mutationFn: (as: Approver[]) => api.saveApprovers(as),
    onSettled: () => queryClient.invalidateQueries({ queryKey: keys.approvers }),
  }))
  const set = (p: Approver, on: boolean) => save.mutate(on ? [...named, p] : named.filter((a) => a.slack_user !== p.slack_user))
</script>

<div class="card">
  <Card title="Who may apply plans from Slack">
    <div class="stack tight">
      <p class="quiet small">
        A plan changes uniflow itself. {named.length ? 'Only those ticked may apply one from its thread.' : 'No one is ticked, so anyone in the channel may.'}
        In this web UI, whoever reaches it may.
      </p>
      {#each people as p (p.slack_user)}
        <wa-checkbox checked={may(p)} disabled={save.isPending} onchange={(e: Event) => set(p, checked(e))}>{p.name}</wa-checkbox>
      {:else}
        <p class="quiet small">{approvers.data?.problem ?? 'Connect Slack to pick from its people.'}</p>
      {/each}
      <ErrorNote error={save.error} />
    </div>
  </Card>
</div>

<style>
  .card {
    max-width: var(--uf-form-max);
  }
</style>
