<script lang="ts">
  // Whom skills, documents and MCP servers are given to, each a place to
  // drop one on.
  import type { Gift, Target } from '#lib/knowledge.ts'

  let { targets, project, icon, hint, gifts, dragging, ondrop, onremove, onalways }: {
    targets: Target[]
    project: number
    icon: string
    hint: string
    gifts: Gift[]
    dragging: boolean
    ondrop: (t: Target) => void
    onremove: (g: Gift) => void
    // For what may be in every prompt.
    onalways?: (g: Gift) => void
  } = $props()

  let over = $state('')
  const key = (t: Target) => `${t.persona}/${t.project_id}`

  const of = (persona: string, project_id: number) => gifts.filter((g) => g.persona === persona && g.project_id === project_id)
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
      {#each own as g (g.id)}
        <div class="chip" title={g.about}>
          <wa-icon name={icon}></wa-icon>
          <span class="name">{g.name}</span>
          {#if onalways}
            <wa-button size="s" appearance={g.always ? 'filled' : 'plain'} onclick={() => onalways(g)}
              title={g.always ? 'Its whole text is in every prompt' : 'The agent is told of it and reads it when it needs to'}>
              {g.always ? 'always in the prompt' : 'read as needed'}
            </wa-button>
          {/if}
          <wa-button size="s" appearance="plain" onclick={() => onremove(g)}><wa-icon name="xmark" label="Take away"></wa-icon></wa-button>
        </div>
      {/each}
      {#each more as g (g.id)}
        <div class="chip quiet" title={g.about}>
          <wa-icon name={icon}></wa-icon>
          <span class="name">{g.name}</span>
          <a href="/knowledge">in every project</a>
        </div>
      {/each}
      {#if !own.length && !more.length}<div class="quiet hint">{hint}</div>{/if}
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
