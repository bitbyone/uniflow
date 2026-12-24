<script lang="ts">
  // Whom skills and documents are given to, each a place to drop one on.
  import { kindIcon, sourceName, type Target } from '#lib/knowledge.ts'
  import type { Assignment, Item, KnowledgeKind, Source } from '#lib/types.ts'

  let { targets, project, kind, sources, items, assignments, dragging, ondrop, onremove, onalways }: {
    targets: Target[]
    project: number
    kind: KnowledgeKind
    sources: Source[]
    items: Item[]
    assignments: Assignment[]
    dragging: boolean
    ondrop: (t: Target) => void
    onremove: (a: Assignment) => void
    onalways: (a: Assignment, always: boolean) => void
  } = $props()

  let over = $state('')
  const key = (t: Target) => `${t.persona}/${t.project_id}`

  // What an assignment gives, as its chip says it.
  function thing(a: Assignment): { name: string; kind: KnowledgeKind; about: string } | undefined {
    if (a.item_id) {
      const i = items.find((i) => i.id === a.item_id)
      return i && { name: i.name, kind: i.kind, about: i.description }
    }
    const s = sources.find((s) => s.id === a.source_id)
    return s && { name: `all of ${sourceName(s)}`, kind: s.kind, about: `${items.filter((i) => i.source_id === s.id).length} items, and those added to it later` }
  }
  const of = (persona: string, project_id: number) =>
    assignments.filter((a) => a.persona === persona && a.project_id === project_id)
      .map((a) => ({ a, t: thing(a) })).filter(({ t }) => t?.kind === kind)
  // In a project, a persona has what it has everywhere too.
  const inherited = (t: Target) => (project && t.persona ? of(t.persona, 0) : [])
</script>

<div class="targets">
  {#each targets as t (key(t))}
    {@const own = of(t.persona, t.project_id)}
    {@const more = inherited(t)}
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <section class="panel" class:dragging class:over={over === key(t)}
      ondragover={(e) => { e.preventDefault(); over = key(t) }}
      ondragleave={(e) => { if (!e.currentTarget.contains(e.relatedTarget as Node | null)) over = '' }}
      ondrop={(e) => { e.preventDefault(); over = ''; ondrop(t) }}>
      <h2><span>{t.icon}</span> {t.name}</h2>
      {#each own as { a, t: th } (a.id)}
        <div class="chip" title={th?.about}>
          <wa-icon name={kindIcon[kind]}></wa-icon>
          <span class="name">{th?.name}</span>
          {#if kind === 'doc'}
            <wa-button size="s" appearance={a.always ? 'filled' : 'plain'} onclick={() => onalways(a, !a.always)}
              title={a.always ? 'Its whole text is in every prompt' : 'The agent is told of it and reads it when it needs to'}>
              {a.always ? 'always in the prompt' : 'read as needed'}
            </wa-button>
          {/if}
          <wa-button size="s" appearance="plain" onclick={() => onremove(a)}><wa-icon name="xmark" label="Take away"></wa-icon></wa-button>
        </div>
      {/each}
      {#each more as { a, t: th } (a.id)}
        <div class="chip quiet" title={th?.about}>
          <wa-icon name={kindIcon[kind]}></wa-icon>
          <span class="name">{th?.name}</span>
          <a href="/knowledge">in every project</a>
        </div>
      {/each}
      {#if !own.length && !more.length}<div class="quiet hint">{kind === 'skill' ? 'Drop skills here' : 'Drop documents here'}</div>{/if}
    </section>
  {/each}
</div>

<style>
  .targets {
    position: sticky;
    top: calc(3rem + var(--wa-space-m));
    display: grid;
    gap: var(--wa-space-s);
    max-height: calc(100vh - 3rem - 2 * var(--wa-space-m));
    overflow-y: auto;
  }
  .panel {
    padding: var(--wa-space-s) var(--wa-space-m);
  }
  .panel h2 {
    margin-bottom: var(--wa-space-2xs);
  }
  .dragging {
    border-style: dashed;
    border-color: var(--wa-color-brand-border-normal);
  }
  .over {
    background: var(--wa-color-brand-fill-quiet);
  }
  .chip {
    display: flex;
    align-items: center;
    gap: var(--wa-space-xs);
    min-height: 2rem;
  }
  .name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .chip a,
  .hint {
    font-size: var(--wa-font-size-s);
  }
  @media (max-width: 900px) {
    .targets {
      position: static;
      max-height: none;
    }
  }
</style>
