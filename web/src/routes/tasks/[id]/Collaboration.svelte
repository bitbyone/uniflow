<script lang="ts">
  // How a task's personas worked together: a lane each, a row for each
  // step, arrows for what went from one to another; who wrote to whom, as
  // a graph; and each step's details.
  import { createQuery } from '@tanstack/svelte-query'
  import { money, tokens } from '#lib/format.ts'
  import { q } from '#lib/queries.ts'
  import { edges, trace, type Lane, type Step } from '#lib/trace.ts'
  import type { TaskEvent } from '#lib/types.ts'

  let { taskId, lead, team }: { taskId: number; lead: string; team: string[] } = $props()

  const events = createQuery(() => q.taskEvents(taskId))
  let shown = $state({ tools: true, turns: false, runs: true })
  const t = $derived(trace(events.data ?? [], lead, team, shown))
  const graph = $derived(edges(t.steps))
  let selected = $state<number | null>(null)
  const chosen = $derived(selected === null ? undefined : (events.data ?? []).find((e) => e.id === selected))

  // Geometry: a time gutter, a column per lane as wide as the panel
  // allows, room on the right for the last lane's labels, a row per step.
  const gutter = 64
  const right = 140
  const head = 44
  const rowH = 30
  let avail = $state(0)
  const col = $derived(Math.max(150, Math.min(320, (avail - gutter - right) / Math.max(1, t.lanes.length))))
  const width = $derived(gutter + col * t.lanes.length + right)
  const height = $derived(head + rowH * t.steps.length + 16)
  const x = (lane: string) => gutter + col * (t.lanes.findIndex((l) => l.id === lane) + 0.5)
  const y = (row: number) => head + rowH * (row + 0.5)
  const laneOf = (id: string) => t.lanes.find((l) => l.id === id)
  const color = (l: Lane | undefined) => (l && l.slot ? `var(--series-${l.slot})` : 'var(--neutral)')
  const time = (at: string) => new Date(at).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', second: '2-digit', hourCycle: 'h23' })
  // cut shortens a label to about what fits in px.
  const cut = (s: string, px: number) => {
    const line = s.replace(/\s+/g, ' ').trim()
    const n = Math.max(4, Math.floor(px / 6.6))
    return line.length > n ? `${line.slice(0, n - 1)}…` : line
  }
  const who = (id: string) => (id === 'person' ? 'You' : id)
  const tip = (s: Step) => `${time(s.event.at)} · ${who(s.from)} ${s.verb}${s.to ? ` → ${who(s.to)}` : ''}: ${s.label}`

  // The graph: lanes on a circle, an arc for each direction written in.
  const gSize = 300
  const node = (id: string) => {
    const i = t.lanes.findIndex((l) => l.id === id)
    const a = (2 * Math.PI * i) / Math.max(1, t.lanes.length) - Math.PI / 2
    const r = t.lanes.length > 1 ? gSize / 2 - 46 : 0
    return { x: gSize / 2 + r * Math.cos(a), y: gSize / 2 + r * Math.sin(a) }
  }
  const arc = (from: string, to: string) => {
    const a = node(from)
    const b = node(to)
    // Bent to its right, so that both directions of a pair show, and cut
    // short of the circles at its ends.
    const cx = (a.x + b.x) / 2 + (b.y - a.y) * 0.2
    const cy = (a.y + b.y) / 2 - (b.x - a.x) * 0.2
    const toward = (p: { x: number; y: number }, by: number) => {
      const dx = cx - p.x
      const dy = cy - p.y
      const len = Math.hypot(dx, dy) || 1
      return { x: p.x + (dx / len) * by, y: p.y + (dy / len) * by }
    }
    const s = toward(a, 21)
    const e = toward(b, 26)
    return { d: `M${s.x},${s.y} Q${cx},${cy} ${e.x},${e.y}`, mx: 0.25 * a.x + 0.5 * cx + 0.25 * b.x, my: 0.25 * a.y + 0.5 * cy + 0.25 * b.y }
  }

  const pretty = (v: unknown) => (typeof v === 'string' ? v : JSON.stringify(v, null, 2))
  const detail = (e: TaskEvent) => Object.entries(e.data ?? {}).filter(([k]) => !['text', 'prompt', 'result', 'args', 'usage', 'summary'].includes(k))
</script>

<div class="viz">
  <div class="row filters">
    <span class="quiet">Show</span>
    <wa-checkbox size="s" checked={shown.tools} onchange={(e: Event) => (shown.tools = (e.currentTarget as HTMLInputElement).checked)}>tool calls</wa-checkbox>
    <wa-checkbox size="s" checked={shown.runs} onchange={(e: Event) => (shown.runs = (e.currentTarget as HTMLInputElement).checked)}>runs starting and ending</wa-checkbox>
    <wa-checkbox size="s" checked={shown.turns} onchange={(e: Event) => (shown.turns = (e.currentTarget as HTMLInputElement).checked)}>turns</wa-checkbox>
    <span class="grow"></span>
    <span class="quiet">{(events.data ?? []).length} events</span>
  </div>

  {#if (events.data ?? []).length === 0}
    <p class="quiet">Nothing recorded yet. Tasks started before this view record nothing.</p>
  {:else}
    <div class="grid">
      <section class="panel seq-panel">
        <h3>Sequence</h3>
        <div class="scroller" bind:clientWidth={avail}>
          <svg {width} {height} role="img" aria-label="Who did what, step by step">
            <defs>
              {#each t.lanes as l (l.id)}
                <marker id="arrow-{l.id}" viewBox="0 0 8 8" refX="7" refY="4" markerWidth="8" markerHeight="8" orient="auto-start-reverse">
                  <path d="M0,0 L8,4 L0,8 z" fill={color(l)} />
                </marker>
              {/each}
            </defs>
            {#each t.lanes as l (l.id)}
              <line class="lifeline" x1={x(l.id)} x2={x(l.id)} y1={head - 6} y2={height - 8} />
              <text class="lane-label" x={x(l.id)} y={18} text-anchor="middle">{cut(l.label, col - 16)}</text>
              <rect class="lane-key" x={x(l.id) - 14} y={26} width="28" height="4" rx="2" fill={color(l)} />
              {#if l.lead}<text class="lane-sub" x={x(l.id)} y={40} text-anchor="middle">lead</text>{/if}
            {/each}
            {#each t.bars as b (b.runId)}
              <rect class="bar" x={x(b.lane) - 5} y={y(b.from) - rowH / 2 + 4} width="10" height={Math.max(rowH - 8, (b.to - b.from + 1) * rowH - 8)} rx="4"
                fill={color(laneOf(b.lane))}><title>{b.lane}'s run {b.runId}: {b.state}</title></rect>
            {/each}
            {#each t.steps as s (s.event.id)}
              {@const yy = y(s.row)}
              {@const lane = laneOf(s.from)}
              <g class="step" class:selected={selected === s.event.id} role="button" tabindex="0" onclick={() => (selected = s.event.id)}
                onkeydown={(e) => e.key === 'Enter' && (selected = s.event.id)}>
                <title>{tip(s)}</title>
                <rect class="hit" x="0" y={yy - rowH / 2} {width} height={rowH} />
                <text class="time" x="6" y={yy + 4}>{time(s.event.at)}</text>
                {#if s.shape === 'divider'}
                  <line class="divider" x1={gutter} x2={width - 8} y1={yy} y2={yy} />
                  <text class="divider-label" x={gutter + 8} y={yy - 5}>{s.label}</text>
                {:else if s.shape === 'arrow' && s.to}
                  {@const x1 = x(s.from)}
                  {@const x2 = x(s.to)}
                  <line class="arrow" x1={x1 + Math.sign(x2 - x1) * 7} x2={x2 - Math.sign(x2 - x1) * 9} y1={yy} y2={yy}
                    stroke={color(lane)} marker-end="url(#arrow-{s.from})" />
                  <text class="arrow-label" x={(x1 + x2) / 2} y={yy - 6} text-anchor="middle">
                    <tspan class="verb">{s.verb}</tspan> {cut(s.label, Math.abs(x2 - x1) - 60)}
                  </text>
                {:else}
                  {@const xx = x(s.from)}
                  <circle class="dot" cx={xx} cy={yy} r="5" fill={s.verb === 'fails' || s.verb === 'tool failed' ? 'var(--critical)' : color(lane)} />
                  <text class="dot-label" x={xx + 11} y={yy + 4}><tspan class="verb">{s.verb}</tspan> {cut(s.label, (s.from === t.lanes[t.lanes.length - 1]?.id ? col / 2 + right : col) - 50)}</text>
                {/if}
              </g>
            {/each}
          </svg>
        </div>
      </section>

      <div class="side">
        <section class="panel">
          <h3>Who wrote to whom</h3>
          {#if graph.length === 0}
            <p class="quiet">No one has written to anyone yet.</p>
          {:else}
            <svg width={gSize} height={gSize} viewBox="0 0 {gSize} {gSize}" class="graph" role="img" aria-label="Who wrote to whom">
              <defs>
                {#each t.lanes as l (l.id)}
                  <marker id="g-arrow-{l.id}" viewBox="0 0 8 8" refX="6" refY="4" markerWidth="7" markerHeight="7" orient="auto">
                    <path d="M0,0 L8,4 L0,8 z" fill={color(l)} />
                  </marker>
                {/each}
              </defs>
              {#each graph as g (`${g.from}>${g.to}`)}
                {@const a = arc(g.from, g.to)}
                <path d={a.d} fill="none" stroke={color(laneOf(g.from))} stroke-width={Math.min(6, 1.5 + g.count)} marker-end="url(#g-arrow-{g.from})" opacity="0.85">
                  <title>{who(g.from)} → {who(g.to)}: {Object.entries(g.verbs).map(([v, n]) => `${n}× ${v}`).join(', ')}</title>
                </path>
                <text class="count" x={a.mx} y={a.my} text-anchor="middle" dominant-baseline="middle">{g.count}</text>
              {/each}
              {#each t.lanes as l (l.id)}
                {@const n = node(l.id)}
                <circle cx={n.x} cy={n.y} r="18" fill={color(l)} class="node" />
                <text class="node-label" x={n.x} y={n.y + 32} text-anchor="middle">{l.label}</text>
              {/each}
            </svg>
            <table class="dense edges">
              <tbody>
                {#each graph as g (`${g.from}>${g.to}`)}
                  <tr><td>{who(g.from)} → {who(g.to)}</td><td class="quiet">{Object.entries(g.verbs).map(([v, n]) => `${n}× ${v}`).join(', ')}</td></tr>
                {/each}
              </tbody>
            </table>
          {/if}
        </section>

        <section class="panel">
          <h3>Step</h3>
          {#if !chosen}
            <p class="quiet">Pick a step in the sequence or the list to see what went with it.</p>
          {:else}
            <div class="detail">
              <div class="row"><b>{chosen.kind}</b><span class="quiet">{new Date(chosen.at).toLocaleString([], { hourCycle: 'h23' })}</span></div>
              <div>{chosen.actor}{chosen.target ? ` → ${chosen.target}` : ''}{chosen.run_id ? ` · run ${chosen.run_id}` : ''}</div>
              {#each detail(chosen) as [k, v] (k)}<div class="kv"><span class="quiet">{k}</span> <code>{pretty(v)}</code></div>{/each}
              {#if chosen.data?.usage}
                {@const u = chosen.data.usage as Record<string, number & string>}
                <div class="kv"><span class="quiet">used</span> {tokens((u.input_tokens ?? 0) + (u.output_tokens ?? 0))} tokens · {money(u.cost ?? 0, u.currency)}</div>
              {/if}
              {#each ['text', 'summary', 'args', 'result', 'prompt'] as k (k)}
                {#if chosen.data?.[k]}<div class="kv"><span class="quiet">{k}</span></div><pre class="mono">{pretty(chosen.data[k])}</pre>{/if}
              {/each}
            </div>
          {/if}
        </section>
      </div>
    </div>

    <section class="panel">
      <h3>Steps</h3>
      <table class="dense steps">
        <thead><tr><th>Time</th><th>Who</th><th>What</th><th>To</th><th>Details</th></tr></thead>
        <tbody>
          {#each t.steps as s (s.event.id)}
            <tr class:selected={selected === s.event.id} onclick={() => (selected = s.event.id)}>
              <td class="quiet nowrap">{time(s.event.at)}</td>
              <td class="nowrap"><span class="swatch" style="background: {color(laneOf(s.from))}"></span>{who(s.from)}</td>
              <td class="nowrap">{s.verb}</td>
              <td class="nowrap">{s.to ? who(s.to) : ''}</td>
              <td class="label">{s.label}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </section>
  {/if}
</div>

<style>
  /* The reference palette's categorical slots, in order, one per persona
     by its place on the team; people and uniflow are neutral. */
  .viz {
    --series-1: #2a78d6;
    --series-2: #eb6834;
    --series-3: #1baf7a;
    --series-4: #eda100;
    --series-5: #e87ba4;
    --series-6: #008300;
    --series-7: #6250d6;
    --series-8: #e34948;
    --neutral: #8a8984;
    --critical: #d03b3b;
    --surface: var(--wa-color-surface-default);
  }
  :global(html.wa-dark) .viz {
    --series-1: #3987e5;
    --series-2: #d95926;
    --series-3: #199e70;
    --series-4: #c98500;
    --series-5: #d55181;
    --series-6: #008300;
    --series-7: #9085e9;
    --series-8: #e66767;
    --neutral: #8f8e88;
    --critical: #e66767;
  }
  .row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-xs) var(--wa-space-s);
  }
  .grow {
    flex: 1;
  }
  .filters {
    margin-bottom: var(--wa-space-s);
  }
  .grid {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 22rem);
    gap: var(--wa-space-m);
    margin-bottom: var(--wa-space-m);
  }
  @media (max-width: 1000px) {
    .grid {
      grid-template-columns: minmax(0, 1fr);
    }
  }
  .side {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-m);
    min-width: 0;
  }
  h3 {
    margin: 0 0 var(--wa-space-s);
    font-size: var(--wa-font-size-m);
  }
  .scroller {
    overflow: auto;
    max-height: 70vh;
    -webkit-overflow-scrolling: touch;
  }
  /* At its own size, to be scrolled: the app fits other pictures to
     their box. */
  .scroller svg {
    max-width: none;
    max-height: none;
  }
  svg text {
    font-size: 12px;
    fill: var(--wa-color-text-normal);
  }
  .lane-label {
    font-weight: 600;
    font-size: 13px;
  }
  .lane-sub,
  .time,
  .dot-label,
  .divider-label {
    fill: var(--wa-color-text-quiet);
  }
  .time {
    font-variant-numeric: tabular-nums;
    font-size: 11px;
  }
  .lifeline {
    stroke: var(--wa-color-surface-border);
    stroke-dasharray: 3 4;
  }
  .bar {
    opacity: 0.28;
  }
  .arrow {
    stroke-width: 2;
  }
  .verb {
    font-weight: 600;
  }
  .dot {
    stroke: var(--surface);
    stroke-width: 2;
  }
  .divider {
    stroke: var(--wa-color-surface-border);
  }
  .divider-label {
    font-style: italic;
  }
  .hit {
    fill: transparent;
  }
  .step {
    cursor: pointer;
    outline: none;
  }
  .step:hover .hit,
  .step:focus-visible .hit {
    fill: var(--wa-color-neutral-fill-quiet);
  }
  .step.selected .hit {
    fill: var(--wa-color-brand-fill-quiet);
  }
  .graph {
    display: block;
    max-width: 100%;
    height: auto;
    margin: 0 auto;
  }
  .node {
    stroke: var(--surface);
    stroke-width: 2;
  }
  .node-label {
    font-weight: 600;
  }
  .count {
    font-weight: 600;
    paint-order: stroke;
    stroke: var(--surface);
    stroke-width: 4;
  }
  .edges {
    width: 100%;
    font-size: var(--wa-font-size-s);
  }
  .detail {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-2xs);
    font-size: var(--wa-font-size-s);
    min-width: 0;
  }
  .kv code {
    overflow-wrap: anywhere;
  }
  pre {
    margin: 0;
    max-height: 18rem;
    overflow: auto;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    font-size: var(--wa-font-size-xs);
    padding: var(--wa-space-xs);
    background: var(--wa-color-surface-lowered);
    border-radius: var(--wa-border-radius-m);
  }
  .steps {
    width: 100%;
  }
  .steps tr {
    cursor: pointer;
  }
  .steps tr.selected {
    background: var(--wa-color-brand-fill-quiet);
  }
  .nowrap {
    white-space: nowrap;
  }
  .steps .label {
    overflow-wrap: anywhere;
  }
  .swatch {
    display: inline-block;
    width: 8px;
    height: 8px;
    border-radius: 2px;
    margin-right: 6px;
    vertical-align: middle;
  }
  @media (max-width: 700px) {
    .steps thead {
      display: none;
    }
    .steps tr {
      display: flex;
      flex-wrap: wrap;
      gap: 0 var(--wa-space-s);
      padding-block: var(--wa-space-2xs);
      border-bottom: 1px solid var(--wa-color-surface-border);
    }
    .steps td {
      padding: 0;
      border: none;
    }
    .steps td.label {
      flex: 1 1 100%;
      font-size: var(--wa-font-size-s);
    }
  }
</style>
