<script lang="ts">
  // A flow as a graph: each step a box at its distance from the start,
  // an arrow for each way on, labelled by its outcome; a loop curves back
  // on the right. Clicking a step picks it to edit.
  import { layout, type FlowDef, type Node } from '#lib/flow.ts'

  let { def, team, selected = $bindable() }: { def: FlowDef; team: string[]; selected: string | null } = $props()

  const g = $derived(layout(def))
  const W = 176
  const H = 60
  const gx = 40
  const gy = 58
  const pad = 20
  const loopRoom = 90
  const widest = $derived(Math.max(1, ...Array.from({ length: g.ranks }, (_, r) => g.nodes.filter((n) => n.rank === r).length)))
  const width = $derived(pad * 2 + widest * W + (widest - 1) * gx + loopRoom)
  const height = $derived(pad * 2 + g.ranks * H + (g.ranks - 1) * gy)

  const pos = (id: string) => {
    const n = g.nodes.find((x) => x.id === id)
    if (!n) return { x: pad, y: pad }
    const inRank = g.nodes.filter((x) => x.rank === n.rank).length
    const rowW = inRank * W + (inRank - 1) * gx
    const left = pad + (widest * W + (widest - 1) * gx - rowW) / 2
    return { x: left + n.col * (W + gx), y: pad + n.rank * (H + gy) }
  }
  const slot = (persona?: string) => {
    const i = persona ? team.indexOf(persona) : -1
    return i >= 0 && i < 8 ? `var(--series-${i + 1})` : 'var(--neutral)'
  }
  const color = (n: Node) => (n.id === 'done' ? 'var(--good)' : n.id === 'fail' ? 'var(--critical)' : n.kind === 'ask' ? 'var(--neutral)' : slot(n.step?.persona))
  const who = (n: Node) =>
    n.kind === 'end' ? (n.id === 'done' ? 'the task is done' : 'the task fails') : n.kind === 'ask' ? 'asks you' : n.kind === 'free' ? `${n.step?.persona ?? '?'} leads freely` : (n.step?.persona ?? 'no persona')
  const extra = (n: Node) =>
    [n.step?.max_visits ? `at most ${n.step.max_visits}×` : '', n.step?.model ?? '', n.step?.effort ?? ''].filter(Boolean).join(' · ')

  function path(from: string, to: string, back: boolean, i: number) {
    const a = pos(from)
    const b = pos(to)
    if (back || from === to) {
      // Out of the right of one, back into the right of the other.
      const x1 = a.x + W
      const y1 = a.y + H / 2
      const x2 = b.x + W
      const y2 = b.y + H / 2
      const bulge = Math.max(x1, x2) + 34 + i * 14
      return { d: `M${x1},${y1} C${bulge},${y1} ${bulge},${y2} ${x2 + 8},${y2}`, lx: bulge - 6, ly: (y1 + y2) / 2 }
    }
    const x1 = a.x + W / 2
    const y1 = a.y + H
    const x2 = b.x + W / 2
    const y2 = b.y - 8
    const my = (y1 + y2) / 2
    return { d: `M${x1},${y1} C${x1},${my} ${x2},${my} ${x2},${y2}`, lx: (x1 + x2) / 2, ly: my }
  }
  const cut = (s: string, n: number) => (s.length > n ? `${s.slice(0, n - 1)}…` : s)
</script>

<div class="graph">
  <svg {width} {height} role="img" aria-label="The flow's steps and how it goes from one to another">
    <defs>
      <marker id="flow-arrow" viewBox="0 0 8 8" refX="7" refY="4" markerWidth="8" markerHeight="8" orient="auto-start-reverse">
        <path d="M0,0 L8,4 L0,8 z" class="head" />
      </marker>
    </defs>
    {#each g.arrows as a, i (`${a.from}>${a.to}>${a.label}>${i}`)}
      {@const p = path(a.from, a.to, a.back, g.arrows.filter((x, j) => x.back && j < i).length)}
      <path d={p.d} class="arrow" class:back={a.back} marker-end="url(#flow-arrow)" />
      {#if a.label}<text class="arrow-label" x={p.lx} y={p.ly} text-anchor={a.back ? 'start' : 'middle'} dominant-baseline="middle">{a.label}</text>{/if}
    {/each}
    {#each g.nodes as n (n.id)}
      {@const p = pos(n.id)}
      <g class="node" class:selected={selected === n.id} class:end={n.kind === 'end'} role="button" tabindex="0"
        onclick={() => n.kind !== 'end' && (selected = n.id)} onkeydown={(e) => e.key === 'Enter' && n.kind !== 'end' && (selected = n.id)}>
        <rect x={p.x} y={p.y} width={W} height={H} rx="8" class="box" />
        <rect x={p.x} y={p.y + 8} width="4" height={H - 16} rx="2" fill={color(n)} />
        <text x={p.x + 14} y={p.y + 20} class="name">{cut(n.id, 20)}{#if def.start === n.id} <tspan class="start">· start</tspan>{/if}</text>
        <text x={p.x + 14} y={p.y + 37} class="who">{cut(who(n), 24)}</text>
        {#if extra(n)}<text x={p.x + 14} y={p.y + 52} class="extra">{cut(extra(n), 26)}</text>{/if}
      </g>
    {/each}
  </svg>
</div>

<style>
  .graph {
    --series-1: #2a78d6;
    --series-2: #eb6834;
    --series-3: #1baf7a;
    --series-4: #eda100;
    --series-5: #e87ba4;
    --series-6: #008300;
    --series-7: #6250d6;
    --series-8: #e34948;
    --neutral: #8a8984;
    --good: #0b8a3e;
    --critical: #d03b3b;
    overflow: auto;
  }
  :global(html.wa-dark) .graph {
    --series-1: #3987e5;
    --series-2: #d95926;
    --series-3: #199e70;
    --series-4: #c98500;
    --series-5: #d55181;
    --series-6: #008300;
    --series-7: #9085e9;
    --series-8: #e66767;
    --neutral: #8f8e88;
    --good: #3fb46a;
    --critical: #e66767;
  }
  svg {
    display: block;
    max-width: none;
    max-height: none;
  }
  svg text {
    font-size: 12px;
    fill: var(--wa-color-text-normal);
  }
  .box {
    fill: var(--wa-color-surface-default);
    stroke: var(--wa-color-surface-border);
    stroke-width: 1.5;
  }
  .node {
    cursor: pointer;
    outline: none;
  }
  .node.end {
    cursor: default;
  }
  .node:hover .box,
  .node:focus-visible .box {
    stroke: var(--wa-color-brand-border-normal);
  }
  .node.selected .box {
    stroke: var(--wa-color-brand-border-loud);
    stroke-width: 2.5;
  }
  .name {
    font-weight: 600;
    font-size: 13px;
  }
  .start,
  .who,
  .extra {
    fill: var(--wa-color-text-quiet);
  }
  .extra {
    font-size: 11px;
  }
  .arrow {
    fill: none;
    stroke: var(--wa-color-text-quiet);
    stroke-width: 1.5;
  }
  .arrow.back {
    stroke-dasharray: 5 4;
  }
  .head {
    fill: var(--wa-color-text-quiet);
  }
  .arrow-label {
    font-size: 11px;
    font-weight: 600;
    paint-order: stroke;
    stroke: var(--wa-color-surface-default);
    stroke-width: 4;
  }
</style>
