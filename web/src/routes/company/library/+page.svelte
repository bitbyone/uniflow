<script lang="ts">
  // The blocks kept to be placed in more places: the company's, and those
  // of each project.
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import BlockDialog from '#lib/blocks/BlockDialog.svelte'
  import { Blocks, kindIcon, kindName, newBlock, type Written } from '#lib/blocks/blocks.ts'
  import { companyTabs } from '#lib/blocks/company.ts'
  import WriteDialog from '#lib/blocks/WriteDialog.svelte'
  import { keys, q, queryClient } from '#lib/queries.ts'
  import type { Block, BlockChange } from '#lib/types.ts'
  import Card from '#lib/ui/Card.svelte'
  import Empty from '#lib/ui/Empty.svelte'
  import ErrorNote from '#lib/ui/ErrorNote.svelte'
  import IconButton from '#lib/ui/IconButton.svelte'
  import Page from '#lib/ui/Page.svelte'

  const layout = createQuery(() => q.blocks())
  const personas = createQuery(() => q.personas())
  const projects = createQuery(() => q.projects())
  const names = $derived({ personas: personas.data ?? [], projects: projects.data ?? [] })
  const bs = $derived(new Blocks(layout.data ?? { blocks: [], lists: [], overrides: [] }, { persona: '', project_id: 0 }))
  const kept = $derived(bs.all.filter((b) => b.library))
  const places = $derived([0, ...names.projects.map((p) => p.id)].filter((p) => kept.some((b) => b.project_id === p)))

  let editing = $state<Block | null>(null)
  let writing = $state<'text' | 'group' | null>(null)
  const change = createMutation(() => ({
    mutationFn: (c: BlockChange) => api.changeBlocks(c),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: keys.blocks }),
  }))
  const apply = (c: BlockChange, then?: () => void) => change.mutate(c, { onSuccess: () => then?.() })
  function written(w: Written) {
    if (writing) apply({ blocks: [newBlock(writing, 0, { ...w, library: true })] }, () => (writing = null))
  }
  function drop(b: Block) {
    const used = bs.usedIn(b.id, names).length
    if (used || confirm(`${b.name || kindName[b.kind]} is used nowhere, so it is gone once out of the library. Take it out?`)) apply({ blocks: [{ ...b, library: false }] })
  }
</script>

<Page title="Company" name="Library" subtitle="Blocks kept to be placed in more places" tabs={companyTabs}>
  {#snippet actions()}
    <wa-button onclick={() => (writing = 'group')}><wa-icon slot="start" name="layer-group"></wa-icon> New group</wa-button>
    <wa-button variant="brand" onclick={() => (writing = 'text')}><wa-icon slot="start" name="plus"></wa-icon> New text</wa-button>
  {/snippet}
  <ErrorNote error={layout.error ?? change.error} />
  {#each places as p (p)}
    <Card title={p ? `Only ${names.projects.find((x) => x.id === p)?.name}` : 'For every project'} flush>
      <ul class="list">
        {#each kept.filter((b) => b.project_id === p) as b (b.id)}
          {@const used = bs.usedIn(b.id, names)}
          <li>
            <wa-icon name={kindIcon[b.kind]} class="quiet"></wa-icon>
            <div class="grow"><b>{b.name || kindName[b.kind]}</b><small class="cut">{kindName[b.kind]} · {used.length ? `in ${used.join(', ')}` : 'placed nowhere'}</small></div>
            <IconButton icon="pen" label="Edit {b.name}" onclick={() => (editing = b)} />
            <IconButton icon="xmark" label="Take {b.name} out of the library" onclick={() => drop(b)} />
          </li>
        {/each}
      </ul>
    </Card>
  {:else}
    {#if layout.data}<Card><Empty icon="layer-group">Nothing kept yet. A block placed somewhere comes here when you keep it in the library.</Empty></Card>{/if}
  {/each}
</Page>

{#if editing}
  <BlockDialog block={editing} {bs} {names} editable busy={change.isPending} error={change.error} onsave={(b) => apply({ blocks: [b] }, () => (editing = null))} onclose={() => (editing = null)} />
{/if}
{#if writing}
  <WriteDialog kind={writing} title={writing === 'group' ? 'New group' : 'New text'} library={false} busy={change.isPending} error={change.error} onsave={written} onclose={() => (writing = null)} />
{/if}
