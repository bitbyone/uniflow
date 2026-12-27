import type { SlackChannel } from '#lib/types.ts'

// slackLink opens a channel, or a thread in it: on a phone in Slack's app,
// else on Slack's page, which offers its own. '' when the channel is known
// by its name only; c is what Slack says of it, once it did.
export function slackLink(id: string, thread = '', c?: SlackChannel): string {
  if (!/^[CGD][A-Z0-9]{6,}$/.test(id)) return ''
  if (!c?.team) return `https://slack.com/app_redirect?channel=${id}${thread ? `&message_ts=${thread}` : ''}`
  const page = thread ? `${c.url}/p${thread.replace('.', '')}?thread_ts=${thread}&cid=${id}` : c.url
  // Slack's own scheme knows channels, but not threads.
  const app = thread ? page : `slack://channel?team=${c.team}&id=${id}`
  if (/Android/.test(navigator.userAgent)) {
    // Straight to the app, and to the page without it.
    const [scheme, rest] = app.split('://')
    return `intent://${rest}#Intent;scheme=${scheme};package=com.Slack;S.browser_fallback_url=${encodeURIComponent(page)};end`
  }
  return /iPhone|iPad/.test(navigator.userAgent) ? app : page
}
