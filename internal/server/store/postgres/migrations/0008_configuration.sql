-- Configuration lives in PostgreSQL beside the state (ADR 0021): the
-- YAML files of the config store are imported once, then gone.
CREATE TABLE settings (
    id              boolean PRIMARY KEY DEFAULT true CHECK (id),
    slack_enabled   boolean NOT NULL DEFAULT false,
    -- Sealed with token.key.
    slack_app_token text NOT NULL DEFAULT '',
    slack_bot_token text NOT NULL DEFAULT '',
    kroki_url       text NOT NULL DEFAULT ''
);
INSERT INTO settings DEFAULT VALUES;

CREATE TABLE personas (
    name            text PRIMARY KEY,
    display_name    text NOT NULL,
    icon            text NOT NULL DEFAULT '',
    description     text NOT NULL DEFAULT '',
    prompt_template text NOT NULL,
    agent           text NOT NULL,
    model           text NOT NULL DEFAULT '',
    effort          text NOT NULL DEFAULT '',
    updated_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE projects (
    id            bigserial PRIMARY KEY,
    name          text NOT NULL UNIQUE,
    slack_channel text UNIQUE,
    env           text NOT NULL,
    lead          text NOT NULL REFERENCES personas ON UPDATE CASCADE,
    default_flow  text,
    operator      boolean NOT NULL DEFAULT false,
    created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE project_repos (
    project_id  bigint NOT NULL REFERENCES projects ON DELETE CASCADE,
    position    int NOT NULL,
    url         text NOT NULL,
    base_branch text NOT NULL DEFAULT '',
    PRIMARY KEY (project_id, position)
);

-- The team besides the lead.
CREATE TABLE project_team (
    project_id bigint NOT NULL REFERENCES projects ON DELETE CASCADE,
    persona    text NOT NULL REFERENCES personas ON UPDATE CASCADE,
    position   int NOT NULL,
    PRIMARY KEY (project_id, persona)
);

-- A flow is kept as the YAML it is written in: its schema is the flow's
-- (projects.FlowDef), and its comments stay.
CREATE TABLE project_flows (
    project_id bigint NOT NULL REFERENCES projects ON DELETE CASCADE,
    name       text NOT NULL,
    position   int NOT NULL,
    source     text NOT NULL,
    PRIMARY KEY (project_id, name)
);
ALTER TABLE projects ADD FOREIGN KEY (id, default_flow) REFERENCES project_flows (project_id, name)
    DEFERRABLE INITIALLY DEFERRED;

CREATE TABLE workers (
    id                text PRIMARY KEY,
    hostname          text NOT NULL DEFAULT '',
    approved          boolean NOT NULL DEFAULT false,
    secret_hash       text NOT NULL,
    runner            text NOT NULL DEFAULT '',
    slots             int NOT NULL DEFAULT 0,
    mcp_listen        text NOT NULL DEFAULT '',
    mcp_public_url    text NOT NULL DEFAULT '',
    heartbeat_seconds int NOT NULL DEFAULT 0,
    demo_step_millis  int NOT NULL DEFAULT 0,
    registered_at     timestamptz NOT NULL DEFAULT now()
);

-- The tokens handed out to the workers, for one env or, with env '', all.
CREATE TABLE tokens (
    service    text NOT NULL,
    env        text NOT NULL DEFAULT '',
    -- Sealed with token.key.
    value      text NOT NULL,
    version    text NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (service, env)
);
