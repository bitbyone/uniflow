<script lang="ts">
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { checked, value } from '#lib/dom.ts'
  import { q } from '#lib/queries.ts'
  import type { SettingsChange } from '#lib/types.ts'

  const settings = createQuery(() => q.settings())
  const manifest = createQuery(() => q.slackManifest())
  const createURL = $derived(
    manifest.data ? `https://api.slack.com/apps?new_app=1&manifest_yaml=${encodeURIComponent(manifest.data)}` : undefined,
  )

  // The form starts from the settings as loaded; tokens are never sent back,
  // so their fields start empty and an empty one keeps what is set.
  let form = $state<SettingsChange>({ slack: { enabled: false, app_token: '', bot_token: '' }, kroki_url: '' })
  let loaded = false
  $effect(() => {
    if (settings.data && !loaded) {
      loaded = true
      form = { slack: { enabled: settings.data.slack.enabled, app_token: '', bot_token: '' }, kroki_url: settings.data.kroki_url }
    }
  })

  const save = createMutation(() => ({
    mutationFn: (c: SettingsChange) => api.saveSettings(c),
    onSuccess: () => {
      form.slack.app_token = ''
      form.slack.bot_token = ''
    },
  }))

  function submit(e: SubmitEvent) {
    e.preventDefault()
    save.mutate($state.snapshot(form))
  }

  const tokenHint = (set: boolean | undefined) => (set ? 'Set. Type a new one to replace it.' : 'Not set.')
</script>

<div class="page-title"><h1>Settings</h1></div>

<form class="stack" onsubmit={submit}>
  <section class="panel stack">
    <h2>Slack</h2>
    <ol class="steps">
      <li>
        Create the Slack app from uniflow's manifest; it asks which workspace.
        <wa-button size="s" href={createURL} target="_blank" disabled={!manifest.data}>
          <wa-icon slot="end" name="arrow-up-right-from-square"></wa-icon> Create the Slack app
        </wa-button>
      </li>
      <li>Install it to the workspace, and copy the <b>bot token</b> from <i>OAuth &amp; Permissions</i>.</li>
      <li>In <i>Basic Information</i>, generate an <b>app-level token</b> with <code>connections:write</code>.</li>
      <li>Invite the app to each project's channel (<code>/invite @uniflow</code>), and give the project its channel ID.</li>
    </ol>
    <wa-details summary="Manifest">
      <wa-copy-button value={manifest.data ?? ''}></wa-copy-button>
      <pre class="mono">{manifest.data ?? ''}</pre>
    </wa-details>
    <wa-switch checked={form.slack.enabled} onchange={(e: Event) => (form.slack.enabled = checked(e))}>Connect to Slack</wa-switch>
    <div class="cols">
      <wa-input label="App-level token" type="password" autocomplete="off" placeholder="xapp-…" hint={tokenHint(settings.data?.slack.app_token_set)}
        value={form.slack.app_token} oninput={(e: Event) => (form.slack.app_token = value(e))}></wa-input>
      <wa-input label="Bot token" type="password" autocomplete="off" placeholder="xoxb-…" hint={tokenHint(settings.data?.slack.bot_token_set)}
        value={form.slack.bot_token} oninput={(e: Event) => (form.slack.bot_token = value(e))}></wa-input>
    </div>
  </section>

  <section class="panel stack">
    <h2>Diagrams</h2>
    <wa-input label="Kroki URL" hint="Renders the agents' Mermaid diagrams; without it they are posted as source. `make kroki-up` runs one."
      placeholder="http://127.0.0.1:8000" value={form.kroki_url} oninput={(e: Event) => (form.kroki_url = value(e))}></wa-input>
  </section>

  {#if save.error}<wa-callout variant="danger" size="s">{save.error.message}</wa-callout>{/if}
  {#if save.isSuccess}<wa-callout variant="success" size="s">Saved; it applies now.</wa-callout>{/if}
  <div><wa-button variant="brand" type="submit" loading={save.isPending}>Save</wa-button></div>
</form>

<style>
  .stack {
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-s);
  }
  .cols {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(20rem, 100%), 1fr));
    gap: var(--wa-space-s);
  }
  form {
    max-width: 60rem;
  }
  .steps {
    margin: 0;
    padding-left: var(--wa-space-l);
    display: flex;
    flex-direction: column;
    gap: var(--wa-space-2xs);
  }
  .steps wa-button {
    margin-left: var(--wa-space-xs);
  }
  pre {
    margin: 0;
    font-size: var(--wa-font-size-s);
    white-space: pre-wrap;
  }
</style>
