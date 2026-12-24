<script lang="ts">
  // The agent a persona is, its model and its effort, chosen from what the
  // workers' agents offer.
  import { createQuery } from '@tanstack/svelte-query'
  import { value } from '#lib/dom.ts'
  import { label, offered } from '#lib/offers.ts'
  import { q } from '#lib/queries.ts'
  import type { Offer } from '#lib/types.ts'

  let { agent = $bindable(), model = $bindable(), effort = $bindable() }: { agent: string; model: string; effort: string } = $props()

  const workers = createQuery(() => q.workers())
  const offers = $derived(offered(workers.data ?? []))
  const agents = $derived([...new Set([...offers.keys(), ...(agent ? [agent] : [])])].sort())
  const offer = $derived(offers.get(agent))

  // A value the agent does not offer still shows, to be changed.
  const withCurrent = (list: Offer[], current: string) =>
    current && !list.some((o) => o.value === current) ? [...list, { value: current, name: `${current}, not offered` }] : list

  function pickAgent(e: Event) {
    agent = value(e)
    const o = offers.get(agent)
    if (o?.asked && !o.models.some((m) => m.value === model)) model = ''
    if (o?.asked && !o.efforts.some((m) => m.value === effort)) effort = ''
  }
  const chosen = (e: Event) => (value(e) === '-' ? '' : value(e))
</script>

{#if agents.length}
  <wa-select label="Agent" required value={agent} onchange={pickAgent}>
    {#each agents as a (a)}<wa-option value={a}>{a}{offers.has(a) ? '' : ', on no worker'}</wa-option>{/each}
  </wa-select>
{:else}
  <wa-input label="Agent" required hint="no worker says yet which agents it has" value={agent} oninput={(e: Event) => (agent = value(e))}></wa-input>
{/if}
{#if offer?.asked}
  <wa-select label="Model" value={model || '-'} onchange={(e: Event) => (model = chosen(e))}>
    <wa-option value="-">The agent's default{offer.model ? ` (${offer.model})` : ''}</wa-option>
    {#each withCurrent(offer.models, model) as m (m.value)}<wa-option value={m.value}>{label(m)}</wa-option>{/each}
  </wa-select>
  <wa-select label="Effort" value={effort || '-'} onchange={(e: Event) => (effort = chosen(e))}>
    <wa-option value="-">The agent's default{offer.effort ? ` (${offer.effort})` : ''}</wa-option>
    {#each withCurrent(offer.efforts, effort) as m (m.value)}<wa-option value={m.value}>{label(m)}</wa-option>{/each}
  </wa-select>
{:else}
  <wa-input label="Model" placeholder="the agent's default" hint="Check the env on Workers to choose from what it offers"
    value={model} oninput={(e: Event) => (model = value(e))}></wa-input>
  <wa-input label="Effort" placeholder="the agent's default" value={effort} oninput={(e: Event) => (effort = value(e))}></wa-input>
{/if}
