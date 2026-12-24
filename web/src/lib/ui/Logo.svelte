<script lang="ts">
  // uniflow's logo: the mark on its tile and the name beside it, drawn as
  // lines and not set in a font. The same drawing is in static/ (the tab's
  // and a phone's icon) and docs/logo/ (the README).
  const id = $props.id()
</script>

<svg viewBox="0 0 135.7 32" role="img" aria-label="uniflow">
  <defs>
    <linearGradient id="{id}-tile" x2="1" y2="1"><stop class="from" /><stop class="to" offset="1" /></linearGradient>
    <linearGradient id="{id}-left" gradientUnits="userSpaceOnUse" x1="4" y1="4" x2="14" y2="28"><stop class="ink" /><stop class="ink" offset="1" stop-opacity="0.88" /></linearGradient>
    <linearGradient id="{id}-right" gradientUnits="userSpaceOnUse" x1="28" y1="4" x2="16" y2="28"><stop class="ink" /><stop class="ink" offset="1" stop-opacity="0.4" /></linearGradient>
  </defs>
  <rect width="32" height="32" rx="8.5" fill="url(#{id}-tile)" />
  <rect class="edge" x="0.4" y="0.4" width="31.2" height="31.2" rx="8.1" />
  <g transform="translate(4.8 4.8) scale(0.7)">
    <path fill="url(#{id}-left)" d="M4 4h10v24A10 10 0 0 1 4 18z" />
    <path fill="url(#{id}-right)" d="M18 28V14A10 10 0 0 1 28 4v14a10 10 0 0 1-10 10z" />
  </g>
  <path
    class="name"
    transform="translate(42.2 8.8) scale(0.02057)"
    d="M44 44L44 465A201 201 0 0 0 191 658.6M516 44L516 465A201 201 0 0 1 369 658.6M809 656L809 44L1281 656L1281 44M1582.2 44L1582.2 656M2217.4 44L1993.4 44A110 110 0 0 0 1883.4 154L1883.4 656M1883.4 345L2183.6 345M2481.7 44L2481.7 546A110 110 0 0 0 2591.7 656L2815.7 656M3378.6 44.6A201 201 0 0 0 3314.1 34L3244.1 34A201 201 0 0 0 3043.1 235L3043.1 465A201 201 0 0 0 3244.1 666L3314.1 666A201 201 0 0 0 3515.1 465L3515.1 235A201 201 0 0 0 3504.5 170.5M3752.9 44L3922 656L4126.7 44L4331.4 656L4500.5 44"
  />
</svg>

<style>
  svg {
    display: block;
    height: var(--uf-logo);
  }
  .from {
    stop-color: var(--uf-logo-from);
  }
  .to {
    stop-color: var(--uf-logo-to);
  }
  .ink {
    stop-color: var(--uf-logo-ink);
  }
  .edge {
    fill: none;
    stroke: var(--uf-logo-edge);
    stroke-width: 0.8;
  }
  .name {
    fill: none;
    stroke: currentColor;
    stroke-width: 88;
    stroke-linecap: round;
    stroke-linejoin: round;
  }
</style>
