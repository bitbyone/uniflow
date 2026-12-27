-- Slack apps of the personas' own (ADR 0033), made by uniflow with a token
-- of the person's. The tokens are sealed. bot_user is empty until the app
-- is installed; name and face are what Slack was last given.
ALTER TABLE settings ADD COLUMN slack_user_token text NOT NULL DEFAULT '';

CREATE TABLE slack_apps (
    persona   text PRIMARY KEY REFERENCES personas ON UPDATE CASCADE ON DELETE CASCADE,
    app_id    text NOT NULL UNIQUE,
    app_token text NOT NULL,
    bot_token text NOT NULL DEFAULT '',
    bot_user  text NOT NULL DEFAULT '',
    name      text NOT NULL DEFAULT '',
    face      text NOT NULL DEFAULT ''
);
