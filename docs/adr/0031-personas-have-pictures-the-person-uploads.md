# 0031. Personas have pictures the person uploads

- Status: accepted
- Date: 2026-12-27

## Context

A persona has one of the faces uniflow brings, or a Slack emoji. The
person wants pictures of their own, in the web UI and in Slack alike.

For a post's picture Slack takes only an address it loads itself, or an
emoji. An app cannot add an emoji, and a bot token cannot make a file it
uploaded public. uniflow is reachable over Tailscale only and has no login,
so it must not be on the internet as a whole. The faces it brings are
loaded from its public repository, which is no place for a person's own.

## Decision

- An uploaded picture is a row of `faces`, named by the hash of its
  bytes. A persona refers to one by a foreign key, or has one uniflow
  brings; to all others, both are its `face`.
- The person places the picture in the web UI, moved and zoomed within a
  square, and the browser makes the 512 pixels of it that are sent. The
  server takes a square PNG only, and writes it anew: the processed copy is
  all that is kept, not the picture it was cut from.
- Uploaded pictures are offered to every persona. The person may delete
  one; personas that have it then have their emoji.
- uniflow serves them at `/avatars/<hash>.png`, outside `/api`, so that
  a proxy can let the internet to that path alone.
- *Public address* in Settings says where that is. Posts then name the
  picture there; without it they have the persona's emoji.

## Consequences

- Who knows a picture's address can load it. The hash cannot be guessed,
  and it is posted to Slack anyway.
- Setting the proxy up is the person's: uniflow does not open itself to
  the internet. docs/slack.md says how with Tailscale Funnel.
- A new picture has a new address, so no cache shows an old one, and old
  posts keep theirs, until the picture is deleted. Then they show it only
  as long as Slack has it cached.
- While the machine is off, Slack shows what it has cached.
