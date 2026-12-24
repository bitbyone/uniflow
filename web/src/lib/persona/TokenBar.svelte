<script lang="ts">
  // How much a persona has to read before it starts, of what, and what of
  // the context window that takes.
  import { about, tokens } from '#lib/format.ts'
  import type { PersonaPreview } from '#lib/types.ts'
  import { builtin, sum, tokensOf } from './map.ts'

  let { preview }: { preview: PersonaPreview } = $props()

  const m = $derived(preview.measured)
  const parts = $derived([
    { id: 'agent', name: `${preview.persona.agent} itself, with uniflow's tools`, tokens: m?.own ?? 0 },
    { id: 'uniflow', name: 'How uniflow works', tokens: tokensOf(preview, builtin) },
    { id: 'told', name: 'Instructions', tokens: tokensOf(preview, ['instructions', 'project']) },
    { id: 'skills', name: 'Skills', tokens: tokensOf(preview, ['skills']) },
    { id: 'docs', name: 'Documents', tokens: tokensOf(preview, ['docs']) },
    { id: 'mcp', name: 'MCP servers', tokens: tokensOf(preview, ['mcp']) + preview.mcp_tokens },
  ].filter((p) => p.tokens))
  const total = $derived(sum(parts.map((p) => p.tokens)))
  const later = $derived(sum(preview.knowledge.filter((c) => !c.instead_of).map((c) => c.on_use)))
  const share = $derived(m?.size ? (total / m.size) * 100 : 0)
</script>

<section class="panel">
  <div class="row">
    <b class="total">{about(total)} tokens</b>
    <span>
      {#if m}at the start of each run{:else}from uniflow at the start of each run{/if}{#if m?.size}, <b>{share < 0.1 ? 'under 0.1' : share.toFixed(1)} %</b> of the window of {tokens(m.size)}{/if}
    </span>
    {#if later}<span class="quiet">up to +{about(later).slice(2)} if it reads all its skills and documents</span>{/if}
  </div>
  {#if m?.size}
    <div class="window" role="img" aria-label="{share.toFixed(1)} % of the context window is taken at the start">
      <div class="taken" style="width: {Math.min(100, share)}%"></div>
    </div>
  {/if}
  <div class="bar">
    {#each parts as p (p.id)}<div class={p.id} style="flex-grow: {p.tokens}" title="{p.name}: {about(p.tokens)}"></div>{/each}
  </div>
  <div class="legend">
    {#each parts as p (p.id)}<span><i class={p.id}></i> {p.name} <span class="quiet">{about(p.tokens)}</span></span>{/each}
  </div>
  <p class="quiet">
    {#if m}
      Last measured {tokens(m.start)} at the start of a run of <a href="/tasks/{m.task_id}">task {m.task_id}</a>, <wa-relative-time date={m.at} sync></wa-relative-time>. The rest is estimated from its length.
    {:else}
      What {preview.persona.agent} itself takes, and how big its window is, shows after its first run with this model that reports it.
    {/if}
    The task and its conversation come on top.
  </p>
</section>

<style>
  .panel {
    --agent: #8a8984;
    --uniflow: #0d366b;
    --told: #1c5cab;
    --skills: #2a78d6;
    --docs: #5598e7;
    --mcp: #86b6ef;
    margin-bottom: var(--wa-space-m);
  }
  :global(html.wa-dark) .panel {
    --agent: #8f8e88;
    --uniflow: #cde2fb;
    --told: #86b6ef;
    --skills: #5598e7;
    --docs: #2a78d6;
    --mcp: #1c5cab;
  }
  .row,
  .legend {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: var(--wa-space-2xs) var(--wa-space-s);
  }
  .total {
    font-size: var(--wa-font-size-l);
  }
  .window {
    height: 4px;
    margin-top: var(--wa-space-xs);
    background: var(--wa-color-neutral-fill-normal);
    border-radius: 2px;
  }
  .taken {
    min-width: 3px;
    height: 100%;
    background: var(--wa-color-text-normal);
    border-radius: 2px;
  }
  .bar {
    display: flex;
    gap: 2px;
    height: 14px;
    margin: var(--wa-space-xs) 0;
  }
  .bar > div {
    flex-basis: 0;
    min-width: 3px;
    border-radius: 3px;
  }
  .legend,
  p {
    font-size: var(--wa-font-size-s);
  }
  .legend i {
    display: inline-block;
    width: 10px;
    height: 10px;
    border-radius: 2px;
  }
  .agent { background: var(--agent); }
  .uniflow { background: var(--uniflow); }
  .told { background: var(--told); }
  .skills { background: var(--skills); }
  .docs { background: var(--docs); }
  .mcp { background: var(--mcp); }
  p {
    margin: var(--wa-space-xs) 0 0;
  }
</style>
