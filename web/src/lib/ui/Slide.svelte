<script lang="ts">
  // A name on one line. One too long fades out at its end, slides to it
  // under the mouse, or as its link has the focus, and is whole in the
  // tooltip.
  let { text }: { text: string } = $props()

  let room = $state(0)
  let whole = $state(0)
  const over = $derived(Math.max(0, whole - room))
</script>

<!-- Slow enough to read along. -->
<span class={['slide', { over }]} title={over ? text : undefined} bind:clientWidth={room} style="--over: {over}px; --time: {Math.max(0.4, over / 60)}s"><span bind:offsetWidth={whole}>{text}</span></span>

<style>
  @property --start {
    syntax: '<length>';
    inherits: false;
    initial-value: 0px;
  }
  @property --end {
    syntax: '<length>';
    inherits: false;
    initial-value: 0px;
  }
  .slide {
    /* Over what makes the whole card its link, for the mouse to find it. */
    position: relative;
    z-index: 1;
    display: block;
    overflow: hidden;
    white-space: nowrap;
  }
  .slide > span {
    display: inline-block;
    vertical-align: top;
    transition: translate 0.3s ease-out;
  }
  .over {
    --end: 28px;
    mask-image: linear-gradient(to right, transparent, black var(--start), black calc(100% - var(--end)), transparent);
    transition: --start 0.3s, --end 0.3s;
  }
  .over:hover,
  :global(a:focus-visible) > .over {
    --start: 16px;
    --end: 0px;
    transition: --start 0.3s, --end 0.3s calc(var(--time) - 0.2s);
  }
  .over:hover > span,
  :global(a:focus-visible) > .over > span {
    translate: calc(-1 * var(--over));
    transition: translate var(--time) ease-in-out;
  }
  @media (prefers-reduced-motion: reduce) {
    .over,
    .over > span {
      transition-duration: 0s !important;
      transition-delay: 0s !important;
    }
  }
</style>
