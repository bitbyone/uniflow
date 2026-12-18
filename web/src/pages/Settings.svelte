<script lang="ts">
  import { api } from '../lib/api'
  import type { Settings, SettingsChange } from '../lib/types'

  let current = $state<Settings | null>(null)
  let form = $state<SettingsChange>({ slack: { enabled: false, app_token: '', bot_token: '' }, kroki_url: '' })
  let error = $state('')
  let saved = $state('')

  async function load() {
    current = await api.settings()
    form = { slack: { enabled: current.slack.enabled, app_token: '', bot_token: '' }, kroki_url: current.kroki_url }
  }
  void load()

  async function save(ev: SubmitEvent) {
    ev.preventDefault()
    error = saved = ''
    try {
      current = await api.saveSettings(form)
      form.slack.app_token = form.slack.bot_token = ''
      saved = 'Saved; it applies now.'
    } catch (e) {
      error = (e as Error).message
    }
  }

  const placeholder = (set: boolean | undefined, prefix: string) => (set ? '•••••• set; type to replace' : `${prefix}…`)
</script>

<h1>Settings</h1>
<form class="stack" onsubmit={save}>
  <section class="panel stack">
    <h2>Slack</h2>
    <p class="muted small">
      A Slack app in Socket Mode: an app-level token (<code>connections:write</code>) and a bot token with
      <code>chat:write</code>, <code>chat:write.customize</code>, <code>channels:history</code>, <code>files:write</code>,
      <code>users:read</code>, subscribed to <code>message.channels</code>. Each project names its channel.
    </p>
    <label class="check"><input type="checkbox" bind:checked={form.slack.enabled} /> Connect to Slack</label>
    <div class="cols">
      <label>App-level token<input type="password" autocomplete="off" bind:value={form.slack.app_token} placeholder={placeholder(current?.slack.app_token_set, 'xapp-')} /></label>
      <label>Bot token<input type="password" autocomplete="off" bind:value={form.slack.bot_token} placeholder={placeholder(current?.slack.bot_token_set, 'xoxb-')} /></label>
    </div>
  </section>

  <section class="panel stack">
    <h2>Diagrams</h2>
    <label>Kroki URL, which renders the agents' Mermaid diagrams; without it they are posted as source
      <input bind:value={form.kroki_url} placeholder="http://localhost:8000" />
    </label>
  </section>

  {#if error}<p class="error">{error}</p>{/if}
  {#if saved}<p class="muted">{saved}</p>{/if}
  <div class="row"><button class="primary">Save</button></div>
</form>

<style>
  .cols { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(260px, 100%), 1fr)); gap: 12px; }
  .check { flex-direction: row; align-items: center; gap: 8px; color: var(--text); font-size: 14px; }
  .check input { width: auto; }
</style>
