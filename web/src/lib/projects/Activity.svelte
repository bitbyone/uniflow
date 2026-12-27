<script lang="ts">
  // How many tasks were opened each day, as bars; the bubble has the
  // numbers.
  import type { Overview } from '#lib/types.ts'
  import Pop from '#lib/ui/Pop.svelte'

  let { days }: { days: Overview['days'] } = $props()

  // A lone task is no peak.
  const most = $derived(Math.max(5, ...days.map((d) => d.tasks)))
  const total = $derived(days.reduce((n, d) => n + d.tasks, 0))
  const busy = $derived(days.filter((d) => d.tasks).reverse())
  // At noon: a date alone is midnight in UTC, another day in the west.
  const day = (date: string) => new Date(`${date}T12:00`).toLocaleDateString('en', { weekday: 'short', day: 'numeric', month: 'short' })
</script>

<Pop label="{total} tasks in {days.length} days">
  {#snippet trigger()}
    <span class="bars">{#each days as d (d.date)}<i class:none={!d.tasks} style="--of: {d.tasks / most}"></i>{/each}</span>
  {/snippet}
  <div class="days">
    <b>{total} {total === 1 ? 'task' : 'tasks'} in {days.length} days</b>
    {#each busy as d (d.date)}<span class="quiet">{day(d.date)}</span><span class="num">{d.tasks}</span>{/each}
  </div>
</Pop>

<style>
  .bars {
    display: flex;
    align-items: flex-end;
    gap: var(--wa-space-3xs);
    height: 24px;
  }
  i {
    width: 5px;
    height: max(4px, calc(var(--of) * 100%));
    border-radius: 2px 2px 0 0;
    background: var(--uf-series-1);
  }
  .none {
    height: 2px;
    border-radius: 1px;
    background: var(--uf-line);
  }
  .days {
    display: grid;
    grid-template-columns: 1fr auto;
    gap: var(--wa-space-2xs) var(--wa-space-l);
  }
  b {
    grid-column: 1 / -1;
    font-weight: var(--wa-font-weight-semibold);
  }
</style>
