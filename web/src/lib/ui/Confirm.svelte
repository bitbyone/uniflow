<script lang="ts">
  // The question confirmed() asks.
  import type { Question } from './confirm.svelte.ts'
  import Dialog from './Dialog.svelte'

  let { question, answer }: { question: Question; answer: (yes: boolean) => void } = $props()

  let open = $state(true)
  let yes = false
  const lines = $derived((question.lines ?? []).filter(Boolean))
</script>

<Dialog title={question.title} size="s" label={question.label} danger={question.danger} bind:open onclose={() => answer(yes)}
  onsubmit={() => { yes = true; open = false }}>
  {#each lines as line (line)}<p>{line}</p>{/each}
</Dialog>
