# Slack

uniflow talks to people through one Slack app in Socket Mode, so the
control plane needs no public URL. Its manifest is
[`internal/server/slack/manifest.yaml`](../internal/server/slack/manifest.yaml).

1. In the web UI, open **Settings** and click **Create the Slack app**. It
   opens Slack with the manifest filled in, and Slack asks which workspace.
   Without the UI, paste the manifest into *Create New App → From a
   manifest* at <https://api.slack.com/apps>.
2. **Install to Workspace**, then copy the *Bot User OAuth Token*
   (`xoxb-…`) from *OAuth & Permissions*.
3. In *Basic Information → App-Level Tokens*, generate a token with the
   `connections:write` scope (`xapp-…`).
4. Paste both into **Settings**, turn on *Connect to Slack*, and save. It
   connects at once.
5. For each project, invite the app to its channel (`/invite @uniflow`),
   and give the project the channel's ID: *channel details → About*, at
   the bottom (`C…`).

*Open in Slack* in the web UI goes straight to Slack's app on a phone,
and to Slack's page on a computer or without the app.

A top-level message in the channel opens a thread, and replies in it
go to its agents. An agent's question offers its answers as buttons,
listed above them with what each means where the agent says; a reply in
the thread answers it as well.

How a thread stands is a reaction, on its first message and on the last one
a person wrote ([ADR 0038](adr/0038-in-slack-a-threads-state-is-a-reaction.md)):

| Reaction | The thread |
| --- | --- |
| :eyes: `eyes` | waits for a worker |
| `uniflow-working`, else :gear: `gear` | is worked on |
| :raising_hand: `raising_hand` | waits for you |
| :white_check_mark: `white_check_mark` | is done |
| :warning: `warning` | failed; a message in it says why |

React with :x: to the first message or to one a person wrote to end the
thread. A message in it opens it again.

Slack's own emoji do not move. For one that does, add
[`docs/slack/uniflow-working.gif`](slack/uniflow-working.gif) to the
workspace as `:uniflow-working:` (*Add emoji* in the emoji picker); uniflow
takes it from then on.

Files sent with a message go to the agent as well, up to ten of 25 MB
each: screenshots, documents, logs. When uniflow is called into a thread,
those sent there before come too
([ADR 0035](adr/0035-people-send-agents-files.md)).

A room's channel ([ADR 0029](adr/0029-company-agents-work-in-rooms.md)) is
set up the same, under **Company → Rooms**. There uniflow speaks only when
spoken to: mention `@uniflow`, or start with an agent's name or ID (`chief: …`),
in the channel or within a thread. Who may apply the plans its agents
propose is under **Settings**.

A persona's posts have its face, or its *Slack emoji* when it has none.
Slack cannot reach uniflow, so it loads the faces from
[`docs/faces`](faces) in this public repository on GitHub, at a commit
fixed in `internal/server/slack/slack.go`.

A picture you upload for a persona is only in uniflow's database, so Slack
needs an address the internet reaches, set as *Public address* under
**Settings**; without one, those posts have the emoji. Let the internet
reach `/avatars` and nothing else, as uniflow has no login
([ADR 0031](adr/0031-personas-have-pictures-the-person-uploads.md)). With
Tailscale Funnel, on a port of its own beside the tailnet's:

```sh
tailscale funnel --bg --https=8443 --set-path=/avatars http://127.0.0.1:8080/avatars
```

The address is then `https://<machine>.<tailnet>.ts.net:8443`.

Agents write Markdown; it is posted in Slack's own notation: bold, italics,
struck text, links, lists and code, headings as bold lines and tables as
text of fixed width.

### Personas with apps of their own

A persona may have a Slack app of its own
([ADR 0033](adr/0033-personas-may-have-slack-apps-of-their-own.md)): it is
mentioned as `@Boss`, with its picture, and posts as itself. uniflow makes,
changes and installs these apps; you let it, once:

1. In the settings of the uniflow app at <https://api.slack.com/apps>, open
   *OAuth & Permissions* and add three **User Token Scopes**:
   `app_configurations:read`, `app_configurations:write` and
   `managed_apps:install`.
2. **Reinstall to Workspace**, and copy the *User OAuth Token* (`xoxp-…`)
   into **Settings** as the *User token*. It makes and installs apps in
   your name, so treat it as a password.
3. **Edit persona → Give it a Slack app**. uniflow invites the app into
   the channels the persona works in.

Each takes one of the apps the workspace may have, ten on Slack's free
plan.

| Scope | For |
| --- | --- |
| `channels:history`, `groups:history` | messages in a project's public or private channel |
| `chat:write` | threads, questions |
| `reactions:write` | how a thread stands |
| `reactions:read` | a cross that ends a thread |
| `chat:write.customize` | posts under a persona's name and icon |
| `files:write` | diagrams and the agents' pictures |
| `files:read` | the files people send |
| `users:read` | the names of who wrote, and the people a plan invites |
| `channels:read`, `groups:read` | a plan's channel found by its name; a project's channel by name in the web UI, with what it is about |
| `channels:join` | a plan's public channel that is there already joined |
| `channels:manage`, `groups:write` | a plan's channel made, and people invited to it |

When the adapter calls a new Slack method, add its scope here and to the
manifest. An installed app then needs reinstalling.
