<script lang="ts">
  // Giving a thing by a menu, for a keyboard or a phone.
  import type { Target } from '#lib/knowledge.ts'
  import IconButton from '#lib/ui/IconButton.svelte'

  let { targets, ongive }: { targets: Target[]; ongive: (to: Target) => void } = $props()

  function picked(e: Event) {
    const to = targets[Number((e as CustomEvent<{ item: { value: string } }>).detail.item.value)]
    if (to) ongive(to)
  }
</script>

<wa-dropdown onwa-select={picked}>
  <IconButton slot="trigger" icon="users" label="Give to" />
  {#each targets as to, i (`${to.persona}/${to.project_id}`)}
    <wa-dropdown-item value={String(i)}>{to.icon} {to.name}</wa-dropdown-item>
  {/each}
</wa-dropdown>
