<script lang="ts">
  // The filter that makes what is behind a bar seen as through a lens:
  // larger and softer in the middle, as it is at the edges. Used as
  // backdrop-filter: url(#id), which only Chromium draws.
  let { id, width, height, zoom = 1.15, blur = 5 }: {
    id: string
    width: number
    height: number
    // How many times larger the middle is.
    zoom?: number
    // How soft the middle is, in px.
    blur?: number
  } = $props()

  // Two pictures the filter reads: how far each point looks towards the
  // middle, as red and green around a half, and how soft it is, as alpha.
  function draw(w: number, h: number) {
    const canvas = document.createElement('canvas')
    canvas.width = w
    canvas.height = h
    const ctx = canvas.getContext('2d')!
    const shift = ctx.createImageData(w, h)
    const soft = ctx.createImageData(w, h)
    const most = ((1 - 1 / zoom) * Math.max(w, h)) / 2
    for (let i = 0; i < w * h; i++) {
      const x = (i % w) + 0.5 - w / 2
      const y = Math.floor(i / w) + 0.5 - h / 2
      const across = 1 - (2 * x / w) ** 2
      const pull = (1 - 1 / zoom) * across * (1 - (2 * y / h) ** 2)
      shift.data.set([127.5 * (1 - (x * pull) / most), 127.5 * (1 - (y * pull) / most), 0, 255], i * 4)
      soft.data[i * 4 + 3] = 255 * Math.sqrt(across)
    }
    const url = (d: ImageData) => {
      ctx.putImageData(d, 0, 0)
      return canvas.toDataURL()
    }
    return { shift: url(shift), soft: url(soft), scale: 2 * most }
  }

  const lens = $derived(width && height ? draw(width, height) : undefined)
</script>

{#if lens}
  <svg width="0" height="0" aria-hidden="true">
    <filter {id} x="0" y="0" {width} {height} filterUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
      <feImage href={lens.shift} x="0" y="0" {width} {height} result="shift" />
      <feDisplacementMap in="SourceGraphic" in2="shift" scale={lens.scale} xChannelSelector="R" yChannelSelector="G" result="large" />
      <feGaussianBlur in="large" stdDeviation={blur} result="blurred" />
      <feImage href={lens.soft} x="0" y="0" {width} {height} result="soft" />
      <feComposite in="blurred" in2="soft" operator="in" result="middle" />
      <feMerge>
        <feMergeNode in="large" />
        <feMergeNode in="middle" />
      </feMerge>
    </filter>
  </svg>
{/if}

<style>
  svg {
    position: absolute;
  }
</style>
