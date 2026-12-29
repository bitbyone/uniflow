<script lang="ts">
  // The prompt a level's blocks make, part by part, with where each comes
  // from and about how many tokens it takes.
  import { createQuery } from '@tanstack/svelte-query'
  import { about, tokens } from '#lib/format.ts'
  import { q } from '#lib/queries.ts'
  import type { PersonaPreview, PromptPart } from '#lib/types.ts'
  import { levelKind, type LevelKind, type Names } from './blocks.ts'

  let { preview, names, levelOf, hit, onhit, full }: {
    preview: PersonaPreview
    names: Names
    levelOf: (l: { persona: string; project_id: number }) => string
    hit: number
    onhit: (block: number) => void
    // Whether it is a persona in a project, which a run gets whole.
    full: boolean
  } = $props()

  const texts = createQuery(() => q.texts())
  type Kind = LevelKind | 'uniflow'
  const kindOf = (p: PromptPart): Kind => (p.block ? levelKind(p.block.level) : 'uniflow')
  const label = (p: PromptPart) =>
    p.block ? [...p.block.path, p.block.block.name].join(' › ') : (texts.data?.texts.find((t) => t.key === p.said)?.title ?? p.kind)
  const sums = $derived.by(() => {
    const out = new Map<Kind, number>()
    for (const p of preview.parts) out.set(kindOf(p), (out.get(kindOf(p)) ?? 0) + p.tokens)
    if (preview.mcp_tokens) out.set('uniflow', (out.get('uniflow') ?? 0) + preview.mcp_tokens)
    return [...out]
  })
  const legend: Record<Kind, string> = { company: 'Company', persona: '', project: '', here: 'Only here', uniflow: 'uniflow' }
  const name = (k: Kind) => {
    if (k === 'persona') return preview.persona.display_name || 'The persona'
    if (k === 'project') return names.projects.find((p) => preview.parts.some((x) => x.block?.level.project_id === p.id))?.name ?? 'The project'
    return legend[k]
  }
  const m = $derived(preview.measured)
</script>

<aside class="prompt" aria-label="The prompt">
  <div class="head">
    <div class="row tight">
      <h2>The prompt it makes</h2>
      <span class="grow"></span>
      <span class="quiet small num">{about(preview.tokens)} tokens</span>
    </div>
    <div class="bar">{#each sums as [k, n] (k)}<i style="--c: var(--uf-level-{k}); flex-grow: {n}"></i>{/each}</div>
    <div class="legend">{#each sums as [k, n] (k)}<span class="num"><i style="--c: var(--uf-level-{k})"></i>{name(k)} {about(n)}</span>{/each}</div>
    <p class="quiet tiny">
      {#if full}
        The tools of its MCP servers count in{#if m}, and {preview.persona.agent} itself took {tokens(m.own)} more at the start of <a href="/threads/{m.thread_id}">thread {m.thread_id}</a>{/if}.
      {:else}
        What a level after this one adds comes after, then the thread and how to work through uniflow.
      {/if}
    </p>
  </div>
  <div class="parts">
    {#each preview.parts as p, i (i)}
      <div class={['part', { hit: !!p.block && p.block.block.id === hit }]}>
        <button type="button" onclick={() => p.block && onhit(p.block.block.id)} disabled={!p.block}>
          <i style="--c: var(--uf-level-{kindOf(p)})"></i><span class="grow cut">{label(p)}</span>
          {#if p.block}<span class="quiet cut where">{levelOf(p.block.level)}</span>{:else if p.said}<a href="/company/texts?text={p.said}">change</a>{/if}
          <span class="num">{about(p.tokens)}</span>
        </button>
        <pre>{p.text.replace(/^\n+/, '')}</pre>
      </div>
    {:else}
      <p class="quiet small">No blocks yet.</p>
    {/each}
  </div>
</aside>

<style>
  .prompt {
    position: sticky;
    top: var(--uf-sticky-top);
    display: flex;
    flex-direction: column;
    min-width: 0;
    max-height: calc(100dvh - 2 * var(--uf-sticky-top));
    background: var(--uf-card);
    border-radius: var(--uf-radius-card);
    box-shadow: var(--uf-shadow-card);
  }
  .head,
  .parts {
    min-width: 0;
  }
  .head {
    display: grid;
    gap: var(--wa-space-xs);
    padding: var(--wa-space-s) var(--uf-card-pad);
    border-bottom: 1px solid var(--uf-line);
  }
  h2 {
    margin: 0;
    font-size: var(--wa-font-size-m);
  }
  .bar {
    display: flex;
    gap: var(--wa-space-3xs);
    height: 10px;
  }
  .bar i {
    margin: 0;
    flex-basis: 0;
    min-width: 3px;
    background: var(--c);
    border-radius: 3px;
  }
  .legend {
    display: flex;
    flex-wrap: wrap;
    gap: var(--wa-space-3xs) var(--wa-space-m);
    color: var(--wa-color-text-quiet);
    font-size: var(--wa-font-size-xs);
  }
  i {
    display: inline-block;
    flex: none;
    width: 9px;
    height: 9px;
    margin-inline-end: var(--wa-space-2xs);
    background: var(--c);
    border-radius: 3px;
  }
  .parts {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: var(--wa-space-m);
    padding: var(--wa-space-s) var(--uf-card-pad) var(--wa-space-m);
    overflow-y: auto;
  }
  .part {
    display: grid;
    gap: var(--wa-space-xs);
    min-width: 0;
  }
  .part button {
    display: flex;
    width: 100%;
    /* Web Awesome gives every button the height of a control. */
    height: auto;
    min-height: 0;
    min-width: 0;
    align-items: baseline;
    gap: var(--wa-space-xs);
    padding: 0;
    border: 0;
    background: none;
    color: var(--wa-color-text-quiet);
    font: inherit;
    font-size: var(--wa-font-size-xs);
    text-align: start;
    cursor: pointer;
  }
  .part button:disabled {
    cursor: default;
  }
  .part button:hover:not(:disabled) {
    color: var(--wa-color-brand-on-quiet);
  }
  .part button > * {
    min-width: 0;
  }
  .where {
    flex: 0 1 auto;
    max-width: 40%;
  }
  .num {
    flex: none;
  }
  pre {
    margin: 0;
    padding: var(--uf-space-sm) var(--wa-space-s);
    overflow-wrap: anywhere;
    white-space: pre-wrap;
    font: var(--wa-font-size-xs) / 1.55 var(--wa-font-family-code);
    background: var(--uf-sunken);
    border-radius: var(--uf-radius-control);
  }
  .part.hit pre {
    box-shadow: 0 0 0 2px var(--wa-color-brand-50);
  }
  @media (max-width: 900px) {
    .prompt {
      position: static;
      max-height: none;
    }
  }
</style>
