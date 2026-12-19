<script lang="ts">
  // Sets a token the workers keep in their keychains: its value goes to the
  // control plane and the workers, and is never shown again.
  import { createMutation } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { onClosed, value } from '#lib/dom.ts'
  import type { MachineSecret } from '#lib/types.ts'

  let {
    target,
    envs,
    known,
    onclose,
  }: {
    target: { service: string; env: string } | null
    envs: string[]
    // What the machines say of the tokens their envs need: a hint and the
    // page where one is made.
    known: Record<string, MachineSecret>
    onclose: () => void
  } = $props()

  let form = $state({ service: '', env: '', value: '' })
  let other = $state(false)
  const services = $derived([...new Set([...Object.keys(known), 'github', 'copilot', 'anthropic', 'google'])].sort())
  let opened: typeof target = null
  $effect(() => {
    if (target && target !== opened) {
      opened = target
      form = { service: target.service || services[0], env: target.env, value: '' }
      other = false
      save.reset()
    }
  })
  const guide = $derived(known[form.service])

  const save = createMutation(() => ({
    mutationFn: (f: typeof form) => api.setToken(f.service.trim(), f.env, f.value),
    onSuccess: () => close(),
  }))

  function close() {
    form.value = ''
    opened = null
    onclose()
  }

  function submit(e: SubmitEvent) {
    e.preventDefault()
    save.mutate($state.snapshot(form))
  }
</script>

<wa-dialog label="Token" open={!!target} onwa-after-hide={onClosed(close)} style="--width: 36rem">
  {#if target}
    <form class="stack" onsubmit={submit}>
      <p class="quiet">
        Each worker keeps it in its machine's keychain, through <code>unibox secret set</code>; sbx puts it into the
        sandboxes' requests. It is never shown again here: set it anew to replace it.
      </p>
      <div class="cols">
        <wa-select label="Service" value={other ? '-' : form.service}
          onchange={(e: Event) => { other = value(e) === '-'; form.service = other ? '' : value(e) }}>
          {#each services as s (s)}<wa-option value={s}>{s}</wa-option>{/each}
          <wa-option value="-">another…</wa-option>
        </wa-select>
        <wa-select label="For" value={form.env || '*'} onchange={(e: Event) => (form.env = value(e) === '*' ? '' : value(e))}>
          <wa-option value="*">every env</wa-option>
          {#each envs as e (e)}<wa-option value={e}>env {e}</wa-option>{/each}
        </wa-select>
      </div>
      {#if other}
        <wa-input label="Service, as sbx names it" required autocomplete="off" value={form.service}
          oninput={(e: Event) => (form.service = value(e))}></wa-input>
      {/if}
      {#if guide?.hint || guide?.page}
        <wa-callout size="s" variant="neutral">
          {guide.hint}
          {#if guide.page}<a href={guide.page} target="_blank" rel="noreferrer">Make one <wa-icon name="arrow-up-right-from-square"></wa-icon></a>{/if}
        </wa-callout>
      {/if}
      <wa-input label="Token" type="password" password-toggle required autocomplete="off" value={form.value}
        oninput={(e: Event) => (form.value = value(e))}></wa-input>
      {#if save.error}<wa-callout variant="danger" size="s">{save.error.message}</wa-callout>{/if}
      <div class="row">
        <span class="grow"></span>
        <wa-button onclick={close}>Cancel</wa-button>
        <wa-button variant="brand" type="submit" loading={save.isPending}>Hand it to the workers</wa-button>
      </div>
    </form>
  {/if}
</wa-dialog>

<style>
  .stack {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-s);
  }
  .cols {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(14rem, 100%), 1fr));
    gap: var(--wa-space-s);
  }
  .row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--wa-space-xs);
  }
  .grow {
    flex: 1;
  }
  p {
    margin: 0;
  }
</style>
