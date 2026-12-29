<script lang="ts">
  // The one line of something that goes on: what it is and for how long.
  // It turns while it runs, stands while it waits or takes longer than
  // usual, and says how it ended.
  import { clock, now, since } from '#lib/clock.svelte.ts'

  let { text, from, usually, tone = 'going' }: {
    text: string
    // When it began, for one that is still on.
    from?: string
    // Until when it usually takes.
    usually?: string | null
    tone?: 'going' | 'waits' | 'done' | 'failed'
  } = $props()

  const slow = $derived(tone === 'going' && !!usually && now() > new Date(usually).getTime())
</script>

<span class="doing small">
  <span class={['mark', slow ? 'waits' : tone]}></span>
  <span class="text anywhere">{text}{#if slow}<span class="quiet">{' '}· longer than usual</span>{/if}</span>
  {#if from}<span class="time quiet num">{clock(since(from))}</span>{/if}
</span>

<style>
  .doing {
    display: flex;
    align-items: baseline;
    gap: var(--uf-space-sm);
    min-width: 0;
  }
  .text {
    min-width: 0;
  }
  .time {
    flex: none;
    margin-inline-start: auto;
  }
  .mark {
    flex: none;
    align-self: flex-start;
    width: 10px;
    height: 10px;
    margin-top: var(--wa-space-2xs);
    border-radius: 50%;
    background: var(--dot);
  }
  .going {
    border: 2px solid var(--uf-active-fill);
    border-top-color: var(--uf-active-dot);
    background: none;
    animation: turn 0.9s linear infinite;
  }
  .waits {
    --dot: var(--uf-waiting-dot);
  }
  .done {
    --dot: var(--uf-done-dot);
  }
  .failed {
    --dot: var(--uf-failed-dot);
  }
  @keyframes turn {
    to {
      transform: rotate(1turn);
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .going {
      animation: none;
    }
  }
</style>
