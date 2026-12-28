<script lang="ts">
  // Things of one size, to choose from. On a phone they are in one row that
  // is swiped: the last one seen is cut in half and fades, which says that
  // there are more. Elsewhere they wrap.
  import { tick, type Snippet } from 'svelte'
  import { onPhone } from './compose.svelte.ts'

  let { label, count, children }: {
    label: string
    // How many there are.
    count: number
    // The one chosen has aria-pressed.
    children: Snippet
  } = $props()

  // Between them: in rows, and at the least in one that is swiped, where
  // as many are in sight as can be.
  const apart = 8
  const least = 2
  let row = $state<HTMLElement>()
  let room = $state(0)
  let gap = $state(apart)
  let before = $state(false)
  let after = $state(false)

  function look() {
    if (!row) return
    before = row.scrollLeft > 2
    after = row.scrollLeft + row.clientWidth < row.scrollWidth - 2
  }
  // The gaps are as wide as it takes for the edge to cut one in half.
  $effect(() => {
    const item = (row?.firstElementChild as HTMLElement | null)?.offsetWidth ?? 0
    if (!row || !room || !item) return
    const sight = room - parseFloat(getComputedStyle(row).paddingLeft)
    const whole = Math.floor((sight - item / 2) / (item + least))
    const over = onPhone() && whole > 0 && count * (item + apart) - apart > sight
    gap = over ? (sight - (whole + 0.5) * item) / whole : apart
    void tick().then(look)
  })
  // The chosen one is in sight at first.
  $effect(() => {
    const on = row?.querySelector<HTMLElement>('[aria-pressed=true]')
    if (row && on && room) row.scrollLeft = on.offsetLeft - (room - on.offsetWidth) / 2
  })
</script>

<div class={['strip', { before, after }]}>
  <div class="things" role="group" aria-label={label} bind:this={row} bind:clientWidth={room} onscroll={look} style:gap="{gap}px">{@render children()}</div>
</div>

<style>
  .strip {
    position: relative;
    min-width: 0;
  }
  .things {
    position: relative;
    display: flex;
    flex-wrap: wrap;
  }
  .things > :global(*) {
    flex: none;
  }
  @media (max-width: 700px) {
    .things {
      flex-wrap: nowrap;
      /* What is drawn around the chosen one is not cut off. */
      margin: calc(-1 * var(--wa-space-3xs));
      padding: var(--wa-space-3xs);
      overflow-x: auto;
      overscroll-behavior-x: contain;
      scrollbar-width: none;
      --left: 0px;
      --right: 0px;
      mask-image: linear-gradient(to right, transparent, black var(--left), black calc(100% - var(--right)), transparent);
    }
    .before > .things {
      --left: 2rem;
    }
    .after > .things {
      --right: 2rem;
    }
    .strip::before,
    .strip::after {
      content: '';
      position: absolute;
      inset-block: calc(-1 * var(--wa-space-3xs));
      z-index: 1;
      width: 1.75rem;
      opacity: 0;
      backdrop-filter: blur(2px);
      transition: opacity 0.15s;
      pointer-events: none;
    }
    .strip::before {
      left: calc(-1 * var(--wa-space-3xs));
      mask-image: linear-gradient(to left, transparent, black);
    }
    .strip::after {
      right: calc(-1 * var(--wa-space-3xs));
      mask-image: linear-gradient(to right, transparent, black);
    }
    .strip.before::before,
    .strip.after::after {
      opacity: 1;
    }
  }
</style>
