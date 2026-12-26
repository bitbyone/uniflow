-- What personas are told and given is blocks, placed at four levels
-- (ADR 0028). Personas' templates, the extra instructions in a project and
-- the assignments become blocks, and are gone.
CREATE TABLE blocks (
    id         bigserial PRIMARY KEY,
    kind       text NOT NULL CHECK (kind IN ('text', 'group', 'skill', 'doc', 'mcp')),
    -- The one project that may use it; NULL is the company.
    project_id bigint REFERENCES projects ON DELETE CASCADE,
    name       text NOT NULL DEFAULT '',
    text       text NOT NULL DEFAULT '',
    heading    boolean NOT NULL DEFAULT false,
    library    boolean NOT NULL DEFAULT false,
    item_id    bigint REFERENCES knowledge_items ON DELETE CASCADE,
    source_id  bigint REFERENCES knowledge_sources ON DELETE CASCADE,
    always     boolean NOT NULL DEFAULT false,
    server_id  bigint REFERENCES mcp_servers ON DELETE CASCADE,
    -- Kept apart from the tools: one whose tools are all gone gives none.
    only_some  boolean NOT NULL DEFAULT false,
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (kind IN ('skill', 'doc') = (num_nonnulls(item_id, source_id) = 1)),
    CHECK ((kind = 'mcp') = (server_id IS NOT NULL)),
    CONSTRAINT block_server UNIQUE (id, server_id),
    -- A while, to move what was before.
    moved      text
);

-- The blocks a group holds, in order.
CREATE TABLE block_members (
    group_id bigint NOT NULL REFERENCES blocks ON DELETE CASCADE,
    position int NOT NULL,
    block_id bigint NOT NULL REFERENCES blocks ON DELETE CASCADE,
    PRIMARY KEY (group_id, position),
    UNIQUE (group_id, block_id)
);
CREATE INDEX block_members_block ON block_members (block_id);

CREATE TABLE block_tools (
    block_id  bigint NOT NULL,
    server_id bigint NOT NULL,
    tool      text NOT NULL,
    PRIMARY KEY (block_id, tool),
    FOREIGN KEY (block_id, server_id) REFERENCES blocks (id, server_id) ON DELETE CASCADE,
    FOREIGN KEY (server_id, tool) REFERENCES mcp_tools (server_id, name) ON DELETE CASCADE
);
CREATE INDEX block_tools_tool ON block_tools (server_id, tool);

-- The lists of the company (neither), a persona, a project, and a persona
-- in a project.
CREATE TABLE block_lists (
    persona    text REFERENCES personas ON UPDATE CASCADE ON DELETE CASCADE,
    project_id bigint REFERENCES projects ON DELETE CASCADE,
    position   int NOT NULL,
    block_id   bigint NOT NULL REFERENCES blocks ON DELETE CASCADE,
    CONSTRAINT block_list_position UNIQUE NULLS NOT DISTINCT (persona, project_id, position),
    CONSTRAINT block_list_block UNIQUE NULLS NOT DISTINCT (persona, project_id, block_id)
);
CREATE INDEX block_lists_block ON block_lists (block_id);

-- A block a level turns off, or replaces.
CREATE TABLE block_overrides (
    persona     text REFERENCES personas ON UPDATE CASCADE ON DELETE CASCADE,
    project_id  bigint REFERENCES projects ON DELETE CASCADE,
    block_id    bigint NOT NULL REFERENCES blocks ON DELETE CASCADE,
    off         boolean NOT NULL,
    replacement bigint REFERENCES blocks ON DELETE CASCADE,
    CHECK (off OR replacement IS NOT NULL),
    CONSTRAINT block_override UNIQUE NULLS NOT DISTINCT (persona, project_id, block_id)
);
CREATE INDEX block_overrides_block ON block_overrides (block_id);
CREATE INDEX block_overrides_replacement ON block_overrides (replacement);

-- A persona's template is the first block of its list.
INSERT INTO blocks (kind, name, text, moved)
SELECT 'text', 'Instructions',
       btrim(replace(replace(prompt_template, '{{.Persona.DisplayName}}', display_name), '{{.Persona.Name}}', name), E' \t\r\n'),
       'persona:' || name
FROM personas WHERE btrim(prompt_template, E' \t\r\n') <> '';

-- What a persona was told only in a project.
INSERT INTO blocks (kind, project_id, name, text, moved)
SELECT 'text', project_id, 'In this project', btrim(text, E' \t\r\n'), 'instructions:' || project_id || ':' || persona
FROM project_instructions;

INSERT INTO blocks (kind, project_id, item_id, source_id, always, moved)
SELECT CASE WHEN coalesce(i.kind, s.kind) = 'skill' THEN 'skill' ELSE 'doc' END,
       a.project_id, a.item_id, a.source_id, a.always, 'knowledge:' || a.id
FROM knowledge_assignments a
LEFT JOIN knowledge_items i ON i.id = a.item_id
LEFT JOIN knowledge_sources s ON s.id = a.source_id;

INSERT INTO blocks (kind, project_id, server_id, only_some, moved)
SELECT 'mcp', project_id, server_id, only_some, 'mcp:' || id FROM mcp_assignments;

INSERT INTO block_tools (block_id, server_id, tool)
SELECT b.id, t.server_id, t.tool
FROM mcp_assignment_tools t JOIN blocks b ON b.moved = 'mcp:' || t.assignment_id;

-- Each where it was given, in the order it was.
INSERT INTO block_lists (persona, project_id, position, block_id)
SELECT persona, project_id, row_number() OVER (PARTITION BY persona, project_id ORDER BY ord, id) - 1, id
FROM (
    SELECT split_part(b.moved, ':', 2) AS persona, NULL::bigint AS project_id, 0 AS ord, b.id
    FROM blocks b WHERE b.moved LIKE 'persona:%'
    UNION ALL
    SELECT p.persona, p.project_id, 1, b.id
    FROM blocks b JOIN project_instructions p ON b.moved = 'instructions:' || p.project_id || ':' || p.persona
    UNION ALL
    SELECT a.persona, a.project_id, 2, b.id
    FROM blocks b JOIN knowledge_assignments a ON b.moved = 'knowledge:' || a.id
    UNION ALL
    SELECT a.persona, a.project_id, 3, b.id
    FROM blocks b JOIN mcp_assignments a ON b.moved = 'mcp:' || a.id
) placed;

ALTER TABLE blocks DROP COLUMN moved;

DROP TABLE mcp_assignment_tools;
DROP TABLE mcp_assignments;
DROP TABLE knowledge_assignments;
DROP TABLE project_instructions;
ALTER TABLE personas DROP COLUMN prompt_template;
DELETE FROM agent_texts WHERE key IN ('project', 'always');
