<script lang="ts">
  // How much a persona has to read before it starts, of what, and what of
  // the context window that takes.
  import { about, tokens } from '#lib/format.ts'
  import type { PersonaPreview } from '#lib/types.ts'
  import Card from '#lib/ui/Card.svelte'
  import { builtin, sum, tokensOf } from './map.ts'

  let { preview }: { preview: PersonaPreview } = $props()

  const m = $derived(preview.measured)
  const parts = $derived([
    { id: 'agent', name: `${preview.persona.agent} itself, with uniflow's tools`, tokens: m?.own ?? 0 },
    { id: 'uniflow', name: 'How uniflow works', tokens: tokensOf(preview, builtin) },
    { id: 'told', name: 'Instructions', tokens: tokensOf(preview, ['instructions', 'project']) },
    { id: 'skills', name: 'Skills', tokens: tokensOf(preview, ['skills']) },
    { id: 'docs', name: 'Documents', tokens: tokensOf(preview, ['docs', 'always']) },
    { id: 'mcp', name: 'MCP servers', tokens: tokensOf(preview, ['mcp']) + preview.mcp_tokens },
  ].filter((p) => p.tokens))
  const total = $derived(sum(parts.map((p) => p.tokens)))
  const later = $derived(sum(preview.knowledge.filter((c) => !c.instead_of).map((c) => c.on_use)))
  const share = $derived(m?.size ? (total / m.size) * 100 : 0)
</script>

<Card>
  <div class="row tight">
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
  <p class="quiet small">
    {#if m}
      Last measured {tokens(m.start)} at the start of a run of <a href="/tasks/{m.task_id}">task {m.task_id}</a>, <wa-relative-time date={m.at} sync></wa-relative-time>. The rest is estimated from its length.
    {:else}
      What {preview.persona.agent} itself takes, and how big its window is, shows after its first run with this model that reports it.
    {/if}
    The task and its conversation come on top.
  </p>
</Card>

<style>
  .total {
    font-size: var(--wa-font-size-l);
  }
  .window {
    height: 4px;
    margin-top: var(--wa-space-xs);
    background: var(--uf-tray);
    border-radius: var(--uf-radius-chip);
  }
  .taken {
    min-width: 3px;
    height: 100%;
    background: var(--wa-color-text-normal);
    border-radius: inherit;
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
  .legend {
    display: flex;
    flex-wrap: wrap;
    gap: var(--wa-space-2xs) var(--wa-space-m);
    font-size: var(--wa-font-size-xs);
  }
  .legend i {
    display: inline-block;
    width: 10px;
    height: 10px;
    border-radius: 2px;
  }
  .agent { background: var(--uf-context-agent); }
  .uniflow { background: var(--uf-context-uniflow); }
  .told { background: var(--uf-context-told); }
  .skills { background: var(--uf-context-skills); }
  .docs { background: var(--uf-context-docs); }
  .mcp { background: var(--uf-context-mcp); }
  p {
    margin-top: var(--wa-space-xs);
  }
</style>
