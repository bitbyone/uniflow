<script lang="ts">
  import { createMutation, createQuery } from '@tanstack/svelte-query'
  import { api } from '#lib/api.ts'
  import { checked, value } from '#lib/dom.ts'
  import { q } from '#lib/queries.ts'
  import type { SettingsChange } from '#lib/types.ts'
  import Card from '#lib/ui/Card.svelte'
  import Approvers from './Approvers.svelte'
  import FormActions from '#lib/ui/FormActions.svelte'
  import Page from '#lib/ui/Page.svelte'

  const settings = createQuery(() => q.settings())
  const manifest = createQuery(() => q.slackManifest())
  const createURL = $derived(
    manifest.data ? `https://api.slack.com/apps?new_app=1&manifest_yaml=${encodeURIComponent(manifest.data)}` : undefined,
  )

  // The form starts from the settings as loaded; tokens are never sent back,
  // so their fields start empty and an empty one keeps what is set.
  let form = $state<SettingsChange>({ slack: { enabled: false, app_token: '', bot_token: '', user_token: '' }, kroki_url: '', public_url: '' })
  let loaded = false
  $effect(() => {
    if (settings.data && !loaded) {
      loaded = true
      form = { slack: { enabled: settings.data.slack.enabled, app_token: '', bot_token: '', user_token: '' }, kroki_url: settings.data.kroki_url, public_url: settings.data.public_url }
    }
  })

  const save = createMutation(() => ({
    mutationFn: (c: SettingsChange) => api.saveSettings(c),
    onSuccess: () => {
      form.slack.app_token = ''
      form.slack.bot_token = ''
      form.slack.user_token = ''
    },
  }))

  function submit(e: SubmitEvent) {
    e.preventDefault()
    save.mutate($state.snapshot(form))
  }

  const tokenHint = (set: boolean | undefined) => (set ? 'Set. Type a new one to replace it.' : 'Not set.')
</script>

<Page title="Settings" subtitle="What holds for the whole of uniflow">
  <form class="stack" onsubmit={submit}>
    <Card title="Slack">
      <div class="stack">
        <ol class="steps small">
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
          <pre class="wrap">{manifest.data ?? ''}</pre>
        </wa-details>
        <wa-switch checked={form.slack.enabled} onchange={(e: Event) => (form.slack.enabled = checked(e))}>Connect to Slack</wa-switch>
        <div class="fields">
          <wa-input label="App-level token" type="password" autocomplete="off" placeholder="xapp-…" hint={tokenHint(settings.data?.slack.app_token_set)}
            value={form.slack.app_token} oninput={(e: Event) => (form.slack.app_token = value(e))}></wa-input>
          <wa-input label="Bot token" type="password" autocomplete="off" placeholder="xoxb-…" hint={tokenHint(settings.data?.slack.bot_token_set)}
            value={form.slack.bot_token} oninput={(e: Event) => (form.slack.bot_token = value(e))}></wa-input>
        </div>
        <wa-input label="User token" type="password" autocomplete="off" placeholder="xoxp-…" value={form.slack.user_token} oninput={(e: Event) => (form.slack.user_token = value(e))}
          hint="Lets uniflow make Slack apps, so that personas have their own and are mentioned by name. It is the User OAuth Token of the uniflow app, with the user scopes of the manifest. {tokenHint(settings.data?.slack.user_token_set)}"></wa-input>
        <wa-input label="Public address" hint="Where the internet reaches /avatars, and nothing else of uniflow: Slack loads the pictures you upload for personas from there. Without it, it shows their emoji."
          placeholder="https://macbox.example.ts.net:8443" value={form.public_url} oninput={(e: Event) => (form.public_url = value(e))}></wa-input>
      </div>
    </Card>

    <Card title="Diagrams">
      <wa-input label="Kroki URL" hint="Renders the agents' Mermaid diagrams; without it they are posted as source. `make kroki-up` runs one."
        placeholder="http://127.0.0.1:8000" value={form.kroki_url} oninput={(e: Event) => (form.kroki_url = value(e))}></wa-input>
    </Card>

    <FormActions busy={save.isPending} saved={save.isSuccess} error={save.error} />
  </form>
  <Approvers />
</Page>

<style>
  form {
    max-width: var(--uf-form-max);
  }
  .steps {
    display: grid;
    gap: var(--uf-space-sm);
    margin: 0;
    padding-inline-start: var(--wa-space-l);
  }
  .steps wa-button {
    margin-inline-start: var(--wa-space-2xs);
  }
  @media (max-width: 700px) {
    .steps wa-button {
      display: block;
      width: max-content;
      margin: var(--wa-space-xs) 0 0;
    }
  }
</style>
