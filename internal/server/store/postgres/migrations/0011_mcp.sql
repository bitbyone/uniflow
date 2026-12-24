-- MCP servers, and who works with them (ADR 0023).
CREATE TABLE mcp_servers (
    id         bigserial PRIMARY KEY,
    -- The one project that sees it; NULL is every project.
    project_id bigint REFERENCES projects ON DELETE CASCADE,
    name       text NOT NULL UNIQUE,
    url        text NOT NULL,
    auth       text NOT NULL CHECK (auth IN ('none', 'header', 'oauth')),
    header     text NOT NULL DEFAULT '',
    -- A token, or a sign-in; sealed.
    secret     text NOT NULL DEFAULT '',
    checked_at timestamptz NOT NULL,
    error      text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE mcp_tools (
    server_id    bigint NOT NULL REFERENCES mcp_servers ON DELETE CASCADE,
    name         text NOT NULL,
    -- In the server's order.
    position     int NOT NULL,
    title        text NOT NULL,
    description  text NOT NULL,
    input_schema jsonb NOT NULL,
    read_only    boolean NOT NULL,
    hash         text NOT NULL,
    -- The hash and the description the person allowed; '' is not allowed.
    allowed      text NOT NULL,
    was          text NOT NULL,
    decided      boolean NOT NULL,
    PRIMARY KEY (server_id, name)
);

-- To a persona in every project, to a project's team, or to a persona in
-- one project.
CREATE TABLE mcp_assignments (
    id         bigserial PRIMARY KEY,
    server_id  bigint NOT NULL REFERENCES mcp_servers ON DELETE CASCADE,
    persona    text REFERENCES personas ON UPDATE CASCADE ON DELETE CASCADE,
    project_id bigint REFERENCES projects ON DELETE CASCADE,
    CHECK (num_nonnulls(persona, project_id) > 0),
    CONSTRAINT mcp_assignment UNIQUE NULLS NOT DISTINCT (server_id, persona, project_id)
);

-- What each run got. A server that is gone leaves its name.
CREATE TABLE run_mcp (
    run_id    bigint NOT NULL REFERENCES runs ON DELETE CASCADE,
    name      text NOT NULL,
    server_id bigint REFERENCES mcp_servers ON DELETE SET NULL,
    tools     text[] NOT NULL,
    PRIMARY KEY (run_id, name)
);
CREATE INDEX run_mcp_server ON run_mcp (server_id);
