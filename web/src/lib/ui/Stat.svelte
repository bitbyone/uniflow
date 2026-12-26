<script lang="ts">
  // One number that matters, with what it is and a few words of it.
  import type { Tone } from '#lib/format.ts'

  let { icon, tone = 'idle', label, value, note = '' }: { icon: string; tone?: Tone; label: string; value: string | number; note?: string } = $props()
</script>

<div class="stat" style="--fill: var(--uf-{tone}-fill); --text: var(--uf-{tone}-text)">
  <span class="icon"><wa-icon name={icon}></wa-icon></span>
  <span class="label cut">{label}</span>
  <span class="note cut">{note}</span>
  <span class="value">{value}</span>
</div>

<style>
  .stat {
    display: grid;
    grid-template-columns: 36px minmax(0, 1fr) auto;
    column-gap: var(--wa-space-s);
    align-items: center;
    padding: var(--wa-space-s) var(--uf-card-pad);
    background: var(--uf-card);
    border-radius: var(--uf-radius-card);
    box-shadow: var(--uf-shadow-card);
  }
  .icon {
    grid-row: 1 / 3;
    display: grid;
    place-items: center;
    width: 36px;
    height: 36px;
    border-radius: 10px;
    background: var(--fill);
    color: var(--text);
  }
  .label {
    align-self: end;
    color: var(--wa-color-text-quiet);
    font-size: var(--wa-font-size-xs);
    font-weight: var(--wa-font-weight-semibold);
  }
  .note {
    grid-area: 2 / 2;
    align-self: start;
    color: var(--wa-color-text-quiet);
    font-size: var(--wa-font-size-xs);
  }
  .value {
    grid-area: 1 / 3 / 3 / 4;
    font-size: var(--wa-font-size-2xl);
    font-weight: var(--wa-font-weight-heading);
    font-variant-numeric: tabular-nums;
    letter-spacing: -0.02em;
  }
  /* A phone: the number over its name, which has the width then. */
  @media (max-width: 700px) {
    .stat {
      grid-template-columns: 30px minmax(0, 1fr);
      column-gap: var(--wa-space-s);
    }
    .icon {
      width: 30px;
      height: 30px;
      border-radius: var(--uf-radius-control);
    }
    .value {
      grid-area: 1 / 2;
      line-height: 1.15;
    }
    .label {
      grid-area: 2 / 2;
    }
    .note {
      display: none;
    }
  }
</style>
