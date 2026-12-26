<script lang="ts">
  // How a thing stands, in a word: a state by its name, or a tone and a
  // word of one's own.
  import { stateLabel, stateTone, type Tone } from '#lib/format.ts'

  let { state = '', tone, label, title }: { state?: string; tone?: Tone; label?: string; title?: string } = $props()
</script>

<span class={['state', tone ?? stateTone(state)]} {title}>{label ?? stateLabel(state)}</span>

<style>
  .state {
    display: inline-flex;
    align-items: center;
    flex: none;
    gap: var(--wa-space-xs);
    height: 21px;
    padding: 0 var(--uf-space-sm);
    border-radius: var(--wa-border-radius-pill);
    background: var(--fill);
    color: var(--text);
    font-size: var(--wa-font-size-xs);
    font-weight: var(--wa-font-weight-semibold);
    white-space: nowrap;
  }
  .state::before {
    content: '';
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: var(--dot);
  }
  .done {
    --fill: var(--uf-done-fill);
    --text: var(--uf-done-text);
    --dot: var(--uf-done-dot);
  }
  .failed {
    --fill: var(--uf-failed-fill);
    --text: var(--uf-failed-text);
    --dot: var(--uf-failed-dot);
  }
  .active {
    --fill: var(--uf-active-fill);
    --text: var(--uf-active-text);
    --dot: var(--uf-active-dot);
  }
  .waiting {
    --fill: var(--uf-waiting-fill);
    --text: var(--uf-waiting-text);
    --dot: var(--uf-waiting-dot);
  }
  .idle {
    --fill: var(--uf-idle-fill);
    --text: var(--uf-idle-text);
    --dot: var(--uf-idle-dot);
  }
</style>
