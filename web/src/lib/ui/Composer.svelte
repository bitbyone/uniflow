<script lang="ts">
  // The frame a field's text is written in on a phone or a tablet: one line
  // that grows as it needs, or for a text area all there is above the keyboard. It zooms
  // out of the field, and back into it.
  import { untrack } from 'svelte'
  import { keepFocus, writing, type Field } from './compose.svelte.ts'
  import { morph, timing } from './morph.ts'

  let { field }: { field: Field } = $props()

  const f = untrack(() => field)
  const long = f.matches('wa-textarea')
  const label = f.label || f.getAttribute('aria-label') || f.placeholder
  const before = f.value ?? ''
  let text = $state(before)
  let dialog: HTMLDialogElement
  let area: HTMLTextAreaElement
  let frame: HTMLElement
  let sheet: HTMLElement
  let leaving = false

  function show(el: HTMLDialogElement) {
    dialog = el
    // The caret is where it was tapped.
    const at = f.shadowRoot?.querySelector<HTMLInputElement>('input, textarea')?.selectionStart ?? before.length
    // Or it would have the focus back when this closes.
    f.blur()
    el.showModal()
    area.focus()
    area.setSelectionRange(at, at)
    grow()
    zoom()
    // It is here now, not there.
    f.style.opacity = '0'
    return () => (f.style.opacity = '')
  }
  const box = () => (f.shadowRoot?.querySelector('[part~=base]') ?? f).getBoundingClientRect()
  function zoom(back = false) {
    const [from, to] = [{ opacity: 0 }, { opacity: 1 }]
    const fade = back ? [to, from] : [from, to]
    dialog.animate(fade, { ...timing(back), pseudoElement: '::backdrop' })
    area.animate(fade, timing(back))
    const bare = { background: 'transparent' }
    sheet.animate(back ? [{}, bare] : [bare, {}], timing(back))
    for (const el of sheet.children) if (el !== frame) el.animate(fade, timing(back))
    return morph(frame, box(), back)
  }
  async function leave() {
    if (leaving) return
    leaving = true
    // The keyboard goes meanwhile; this stays where it was.
    const { top, height } = dialog.getBoundingClientRect()
    Object.assign(dialog.style, { top: `${top}px`, height: `${height}px` })
    area.blur()
    // The field is there again before this is gone.
    f.style.opacity = ''
    const { duration } = timing(true)
    f.animate({ opacity: [0, 0, 1, 1], offset: [0, 0.5, 0.8, 1] }, duration as number)
    frame.animate({ opacity: [1, 1, 0], offset: [0, 0.7, 1] }, { duration, fill: 'forwards' })
    await zoom(true)
    dialog.close()
  }
  function grow() {
    if (long) return
    area.style.height = 'auto'
    area.style.height = `${area.scrollHeight}px`
  }
  $effect(() => {
    void text
    grow()
  })

  function typed() {
    // A line is one, also when pasted.
    if (!long && /\n/.test(text)) text = text.replace(/\s*\n\s*/g, ' ')
    f.value = text
    f.dispatchEvent(new Event('input', { bubbles: true }))
  }
  function key(e: KeyboardEvent) {
    // Escape closes this, not the dialog under it too.
    if (e.key === 'Escape') e.stopPropagation()
    if (e.key !== 'Enter' || long || e.isComposing) return
    e.preventDefault()
    void leave()
  }
  function closed() {
    if (text !== before) f.dispatchEvent(new Event('change', { bubbles: true }))
    writing.in = null
  }
</script>

<!-- svelte-ignore a11y_no_noninteractive_element_interactions, a11y_click_events_have_key_events -->
<dialog class={{ long }} aria-label={label} {@attach show} onclose={closed} oncancel={(e) => { e.preventDefault(); void leave() }}
  onkeydown={key} onclick={(e) => e.target === e.currentTarget && leave()}>
  <div class="sheet" bind:this={sheet}>
    <label for="composed">{label}</label>
    {#if f.hint && !long}<span class="quiet tiny">{f.hint}</span>{/if}
    <div class="frame" bind:this={frame}>
      <textarea id="composed" class={{ code: f.classList.contains('code') }} rows="1" bind:this={area} bind:value={text} oninput={typed}
        placeholder={f.placeholder} maxlength={f.maxlength} spellcheck={f.spellcheck} enterkeyhint={long ? undefined : 'done'}></textarea>
      <!-- svelte-ignore a11y_no_static_element_interactions -->
      <div class="foot" onmousedown={keepFocus}>
        {#if f.maxlength}<span class="quiet tiny num">{f.maxlength - text.length} left</span>{/if}
        <wa-button class="done" variant="brand" pill onclick={leave}><wa-icon name="check" label="Done"></wa-icon></wa-button>
      </div>
    </div>
  </div>
</dialog>

<style>
  dialog {
    position: fixed;
    inset: var(--uf-seen-top, 0) 0 auto;
    display: flex;
    flex-direction: column;
    align-items: stretch;
    justify-content: flex-end;
    width: 100%;
    max-width: none;
    height: var(--uf-seen, 100dvh);
    max-height: none;
    margin: 0;
    padding: 0;
    border: 0;
    background: none;
    color: inherit;
    overflow: visible;
  }
  dialog::backdrop {
    background: var(--uf-scrim);
  }
  .sheet {
    position: relative;
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-2xs);
    min-height: 0;
    padding: var(--wa-space-s);
    border-radius: var(--uf-radius-panel) var(--uf-radius-panel) 0 0;
    background: var(--uf-card);
  }
  /* Under the keyboard too, as it comes and goes. */
  .sheet::after {
    content: '';
    position: absolute;
    inset: 100% 0 auto;
    height: 100vh;
    background: inherit;
  }
  :global(:root:not([data-keyboard])) .sheet {
    padding-bottom: calc(var(--wa-space-s) + env(safe-area-inset-bottom));
  }
  .long .sheet {
    flex: 1;
    padding-top: calc(var(--wa-space-s) + env(safe-area-inset-top));
    border-radius: 0;
  }
  label {
    font-size: var(--wa-font-size-s);
    font-weight: var(--wa-form-control-label-font-weight);
  }
  textarea {
    flex: 1;
    min-width: 0;
    min-height: 0;
    max-height: 9rem;
    margin: 0;
    padding: var(--wa-space-s);
    border: 0;
    background: none;
    box-shadow: none;
    outline: none;
    color: inherit;
    font: inherit;
    line-height: 1.5;
    resize: none;
  }
  .long textarea {
    max-height: none;
  }
  /* A tablet has room around it. */
  @media (min-width: 701px) {
    .sheet {
      padding-inline: max(var(--wa-space-xl), calc((100% - var(--uf-form-max)) / 2));
    }
    .long .sheet {
      gap: var(--uf-space-sm);
      padding-top: calc(var(--wa-space-l) + env(safe-area-inset-top));
    }
    .long textarea {
      padding: var(--wa-space-m) var(--wa-space-l);
      font-size: var(--wa-font-size-l);
    }
  }
  textarea.code {
    font-family: var(--wa-font-family-code);
    font-size: var(--wa-font-size-s);
  }
  .long .frame {
    flex: 1;
  }
  .frame:not(.long *) {
    flex-direction: row;
    align-items: flex-end;
  }
  /* iOS zooms into smaller letters. */
  @supports (-webkit-touch-callout: none) {
    textarea,
    textarea.code {
      font-size: 1rem;
    }
  }
</style>
