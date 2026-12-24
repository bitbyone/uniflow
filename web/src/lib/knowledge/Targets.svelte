<script lang="ts">
  // Whom skills, documents and MCP servers are given to, each a place to
  // drop one on.
  import type { Gift, Target } from '#lib/knowledge.ts'
  import Card from '#lib/ui/Card.svelte'
  import IconButton from '#lib/ui/IconButton.svelte'

  let { targets, project, icon, hint, gifts, dragging, ondrop, onremove, onalways, onchoose }: {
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
    // For what may be given in part. Of it, what is given more narrowly
    // replaces the rest, instead of adding to it.
    onchoose?: (g: Gift) => void
  } = $props()

  let over = $state('')
  const key = (t: Target) => `${t.persona}/${t.project_id}`

  const of = (persona: string, project_id: number) => gifts.filter((g) => g.persona === persona && g.project_id === project_id)
  // In a project, a persona has what it has everywhere too.
  const inherited = (t: Target) => (project && t.persona ? of(t.persona, 0) : [])
    .filter((g) => !onchoose || !of(t.persona, project).some((o) => o.name === g.name))
  const byTeam = (g: Gift) => !!onchoose && of('', project).some((o) => o.name === g.name)
</script>

<Card title="Given to" flush>
  {#each targets as t (key(t))}
    {@const own = of(t.persona, t.project_id)}
    {@const more = inherited(t)}
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div class="target" class:dragging class:over={over === key(t)}
      ondragover={(e) => { e.preventDefault(); over = key(t) }}
      ondragleave={(e) => { if (!e.currentTarget.contains(e.relatedTarget as Node | null)) over = '' }}
      ondrop={(e) => { e.preventDefault(); over = ''; ondrop(t) }}>
      <h3><span>{t.icon}</span> {t.name}</h3>
      {#each own as g (g.id)}
        <div class="gift" title={g.about}>
          <wa-icon name={icon} class="quiet"></wa-icon>
          <span class="grow cut">{g.name}</span>
          {#if onalways}
            <wa-button size="s" appearance="plain" onclick={() => onalways(g)}
              title={g.always ? 'Its whole text is in every prompt' : 'The agent is told of it and reads it when it needs to'}>
              {g.always ? 'always in the prompt' : 'read as needed'}
            </wa-button>
          {/if}
          {#if onchoose}
            <wa-button size="s" appearance="plain" title="Choose which tools they have" onclick={() => onchoose(g)}>{g.extent}</wa-button>
          {/if}
          <IconButton icon="xmark" label="Take away" onclick={() => onremove(g)} />
        </div>
      {/each}
      {#each more as g (g.id)}
        <div class="gift quiet" title={g.about}>
          <wa-icon name={icon}></wa-icon>
          <span class="grow cut">{g.name}</span>
          {#if byTeam(g)}<span class="tiny">here as the whole team has it</span>
          {:else}<a class="tiny" href="/knowledge{onchoose ? '?kind=mcp' : ''}">{g.extent ? `${g.extent}, ` : ''}in every project</a>{/if}
        </div>
      {/each}
      {#if !own.length && !more.length}<div class="quiet tiny">{hint}</div>{/if}
    </div>
  {/each}
</Card>

<style>
  .target {
    padding: 9px var(--uf-card-pad);
    border-top: 1px solid var(--uf-line);
    font-size: var(--wa-font-size-s);
  }
  .dragging {
    outline: 1px dashed var(--uf-active-dot);
    outline-offset: -4px;
  }
  .over {
    background: var(--uf-active-fill);
  }
  .gift {
    display: flex;
    align-items: center;
    gap: var(--wa-space-xs);
    min-height: var(--uf-control-s);
  }
  .gift wa-icon {
    font-size: var(--uf-icon-s);
  }
</style>
