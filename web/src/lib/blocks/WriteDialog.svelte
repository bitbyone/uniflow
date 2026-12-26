<script lang="ts">
  // A new text or group, or a text that replaces another at one level.
  import { untrack } from 'svelte'
  import { checked, value } from '#lib/dom.ts'
  import Dialog from '#lib/ui/Dialog.svelte'
  import type { Written } from './blocks.ts'

  let { kind, title, name = '', text = '', hint = '', library = true, busy = false, error = null, onsave, onclose }: {
    kind: 'text' | 'group'
    title: string
    name?: string
    text?: string
    // What to write about, when it is empty.
    hint?: string
    // Whether it may be kept in the library.
    library?: boolean
    busy?: boolean
    error?: Error | null
    onsave: (w: Written) => void
    onclose: () => void
  } = $props()

  let open = $state(true)
  let w = $state<Written>(untrack(() => ({ name, text, heading: false, library: kind === 'group' })))
</script>

<Dialog {title} size={kind === 'text' ? 'l' : 's'} bind:open {onclose} onsubmit={() => onsave($state.snapshot(w))} {busy} {error} disabled={!w.name.trim()}
  label={kind === 'group' ? 'Make the group' : 'Save'}>
  <wa-input label="Name" required placeholder={kind === 'group' ? 'Company culture' : 'How we name branches'} value={w.name} oninput={(e: Event) => (w.name = value(e))}></wa-input>
  {#if kind === 'text'}
    <wa-textarea class="code" label="What the agent is told" hint="Plain text, as you would say it to a colleague." rows="14" placeholder={hint}
      value={w.text} oninput={(e: Event) => (w.text = value(e))}></wa-textarea>
  {:else}
    <wa-checkbox checked={w.heading} onchange={(e: Event) => (w.heading = checked(e))}>Put its name above its blocks as a heading</wa-checkbox>
  {/if}
  {#if library}
    <wa-checkbox checked={w.library} onchange={(e: Event) => (w.library = checked(e))}>
      Keep it in the library
      <span slot="hint">To place it elsewhere too.</span>
    </wa-checkbox>
  {/if}
</Dialog>
