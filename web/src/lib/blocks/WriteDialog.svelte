<script lang="ts">
  // A new text or group, or a text that replaces another at one level.
  import { untrack } from 'svelte'
  import { checked, value } from '#lib/dom.ts'
  import Dialog from '#lib/ui/Dialog.svelte'
  import TextEditor from './TextEditor.svelte'
  import type { Level } from '#lib/types.ts'
  import type { Written } from './blocks.ts'

  let { kind, title, name = '', text = '', hint = '', library = true, project = 0, at, busy = false, error = null, onsave, onclose }: {
    kind: 'text' | 'group'
    title: string
    name?: string
    text?: string
    // What to write about, when it is empty.
    hint?: string
    // Whether it may be kept among the blocks.
    library?: boolean
    // Whose it will be, 0 for the company.
    project?: number
    // Who is looked at as getting it.
    at?: Level
    busy?: boolean
    error?: Error | null
    onsave: (w: Written) => void
    onclose: () => void
  } = $props()

  let open = $state(true)
  let w = $state<Written>(untrack(() => ({ name, text, heading: false, library: kind === 'group' })))
</script>

<Dialog {title} size={kind === 'text' ? 'xl' : 's'} bind:open fresh={!text} {onclose} onsubmit={() => onsave($state.snapshot(w))} {busy} {error} disabled={!w.name.trim()}
  label={kind === 'group' ? 'Make the group' : 'Save'}>
  <wa-input label="Name" required placeholder={kind === 'group' ? 'Company culture' : 'How we name branches'} value={w.name} oninput={(e: Event) => (w.name = value(e))}></wa-input>
  {#if kind === 'text'}
    <TextEditor bind:text={w.text} {project} {at} label="What the agent is told" hint="As you would say it to a colleague; badges are filled in for whoever gets it." placeholder={hint} />
  {:else}
    <wa-checkbox checked={w.heading} onchange={(e: Event) => (w.heading = checked(e))}>Put its name above its blocks as a heading</wa-checkbox>
  {/if}
  {#if library}
    <wa-checkbox checked={w.library} onchange={(e: Event) => (w.library = checked(e))}>
      Make it reusable
      <span slot="hint">It is then on the Blocks page too, to be placed elsewhere. Otherwise it is only here.</span>
    </wa-checkbox>
  {/if}
</Dialog>
