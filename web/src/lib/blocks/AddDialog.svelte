<script lang="ts">
  // What may be added to a list or a group, in a dialog.
  import type { Block } from '#lib/types.ts'
  import Dialog from '#lib/ui/Dialog.svelte'
  import type { Blocks, Container } from './blocks.ts'
  import Palette from './Palette.svelte'
  import type { Thing } from './things.ts'

  let { bs, container, title, has, projectName, onpick, onwrite, onclose }: {
    bs: Blocks
    container: Container
    title: string
    has: (t: Thing) => string
    projectName: string
    onpick: (b: Block) => void
    onwrite: (kind: 'text' | 'group') => void
    onclose: () => void
  } = $props()

  let open = $state(true)
</script>

<Dialog {title} size="m" bind:open {onclose}>
  <div class="choose">
    <Palette {bs} {container} {has} {projectName} onpick={(b) => { open = false; onpick(b) }} onwrite={(k) => { open = false; onwrite(k) }} />
  </div>
</Dialog>

<style>
  .choose {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: var(--wa-space-s);
  }
  .choose > :global(.picks) {
    max-height: 46vh;
  }
</style>
