<script lang="ts">
  // What may be put in a text, beside it: clicked through by its kind, or
  // searched. A thing dragged in puts its name.
  import { value } from '#lib/dom.ts'
  import Avatar from '#lib/ui/Avatar.svelte'
  import { fuzzy } from './fuzzy.ts'
  import { ends, type Value } from './values.ts'

  let { all, onpick }: {
    all: Value[]
    // The text it is put in as.
    onpick: (text: string) => void
  } = $props()

  let search = $state('')
  let path = $state<string[]>([])
  // What is open, from the top; it ends where a thing is gone.
  const opened = $derived.by(() => {
    const out: Value[] = []
    let at: Value[] | undefined = all
    for (const key of path) {
      const v: Value | undefined = at?.find((x) => x.key === key)
      if (!v?.has) break
      out.push(v)
      at = v.has
    }
    return out
  })
  const here = $derived(opened.at(-1))
  const rows = $derived.by(() => {
    const want = search.trim()
    if (!want) return (here?.has ?? all).map((v) => ({ v, way: '' }))
    return ends(all).map((e) => ({ v: e.v, way: e.way.slice(e.way.length > 1 ? 1 : 0).join(' › '), hit: fuzzy(want, `${e.way.join(' ')} ${e.v.label}`) }))
      .filter((x) => x.hit).sort((a, b) => b.hit!.score - a.hit!.score).slice(0, 50)
  })
  const deeper = (v: Value) => !search.trim() && !!v.has
  function pick(v: Value) {
    if (deeper(v)) path = [...opened.map((o) => o.key), v.key]
    else if (v.put) onpick(v.put)
  }
  const drag = (v: Value) => (e: DragEvent) => {
    e.dataTransfer!.setData('text/plain', v.put!)
    e.dataTransfer!.effectAllowed = 'copy'
  }
</script>

<div class="values" role="group" aria-label="To put in the text">
  <wa-input data-live size="s" placeholder="Search to put in" aria-label="Search what to put in" with-clear value={search} oninput={(e: Event) => (search = value(e))}>
    <wa-icon slot="start" name="magnifying-glass"></wa-icon>
  </wa-input>
  {#if here && !search.trim()}
    <button type="button" class="back" onclick={() => (path = path.slice(0, opened.length - 1))}>
      <wa-icon name="arrow-left" label="Back"></wa-icon><span class="cut">{opened.map((o) => o.label).join(' › ')}</span>
    </button>
  {/if}
  <div class="rows">
    {#each rows as { v, way } (v.key)}
      <button type="button" class={{ drags: v.put }} draggable={v.put ? 'true' : undefined} title={v.about || undefined} ondragstart={v.put ? drag(v) : undefined} onclick={() => pick(v)}>
        {#if v.persona}<Avatar small icon={v.persona.icon} face={v.persona.face} />{:else if v.icon}<span class="icon"><wa-icon name={v.icon}></wa-icon></span>{/if}
        <span class="what"><b class="cut">{way ? `${way} › ` : ''}{v.label}</b>{#if v.about}<small class="quiet cut">{v.about}</small>{/if}</span>
        {#if deeper(v)}<span class="quiet num small">{v.has!.length}</span><wa-icon class="more" name="chevron-right"></wa-icon>{:else}<wa-icon class="more" name="plus"></wa-icon>{/if}
      </button>
    {:else}
      <span class="quiet small">Nothing like that.</span>
    {/each}
  </div>
</div>

<style>
  .values {
    display: flex;
    flex-direction: column;
    gap: var(--uf-space-sm);
    min-width: 0;
    height: 23rem;
  }
  .rows {
    display: grid;
    flex: 1;
    align-content: start;
    gap: var(--wa-space-2xs);
    min-height: 0;
    overflow-y: auto;
  }
  button {
    display: flex;
    align-items: center;
    gap: var(--uf-space-sm);
    width: 100%;
    min-width: 0;
    height: auto;
    min-height: var(--uf-control);
    padding: var(--wa-space-2xs) var(--uf-space-sm);
    border: 0;
    border-radius: var(--uf-radius-control);
    background: var(--uf-sunken);
    color: inherit;
    font: inherit;
    font-size: var(--wa-font-size-s);
    text-align: start;
    cursor: pointer;
  }
  button:hover {
    background: var(--uf-hover);
  }
  .drags {
    cursor: grab;
  }
  .back {
    background: none;
    font-weight: var(--wa-font-weight-semibold);
  }
  .what {
    display: grid;
    flex: 1;
    min-width: 0;
  }
  b {
    font-weight: var(--wa-font-weight-semibold);
  }
  .icon {
    display: grid;
    flex: none;
    place-items: center;
    width: var(--uf-avatar-s);
    color: var(--wa-color-text-quiet);
  }
  .icon,
  .back wa-icon,
  .more {
    font-size: var(--uf-icon-s);
  }
  .more {
    color: var(--wa-color-text-quiet);
  }
  @media (max-width: 700px) {
    .values {
      height: 16rem;
    }
  }
</style>
