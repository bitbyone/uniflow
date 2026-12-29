import type { SlackChannel } from '#lib/types.ts'
import type { Action } from '#lib/ui/Actions.svelte'

// slackLink opens a channel, or a thread in it: on a phone in Slack's app,
// else on Slack's page, which offers its own. '' when the channel is known
// by its name only; c is what Slack says of it, once it did.
export function slackLink(id: string, thread = '', c?: SlackChannel): string {
  if (!/^[CGD][A-Z0-9]{6,}$/.test(id)) return ''
  if (!c?.team) return `https://slack.com/app_redirect?channel=${id}${thread ? `&message_ts=${thread}` : ''}`
  const page = thread ? `${c.url}/p${thread.replace('.', '')}?thread_ts=${thread}&cid=${id}` : c.url
  // Slack's own scheme opens channels only. A thread is opened by the plain
  // address of its page, which a phone gives to the app; forced on the app
  // by an intent, it ends in the browser.
  if (thread || !onPhone()) return page
  const app = `slack://channel?team=${c.team}&id=${id}`
  if (/Android/.test(navigator.userAgent)) {
    // Straight to the app, and to the page without it.
    return `${app.replace('slack:', 'intent:')}#Intent;scheme=slack;package=com.Slack;S.browser_fallback_url=${encodeURIComponent(page)};end`
  }
  return app
}

const onPhone = () => /Android|iPhone|iPad/.test(navigator.userAgent)

// openInSlack is what opens it, none where there is no link to it.
export function openInSlack(channels: SlackChannel[] | undefined, id: string, thread = ''): (Action & { href: string })[] {
  const href = slackLink(id, thread, channels?.find((c) => c.id === id))
  // An app takes the person away itself; a tab for it would stay empty.
  return href ? [{ label: 'Open in Slack', icon: 'slack', href, target: onPhone() ? undefined : '_blank' }] : []
}
