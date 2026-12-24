-- Skills and documents, and who works with them (ADR 0022).
CREATE TABLE knowledge_sources (
    id            bigserial PRIMARY KEY,
    kind          text NOT NULL CHECK (kind IN ('skill', 'doc')),
    -- The one project that sees it; NULL is every project.
    project_id    bigint REFERENCES projects ON DELETE CASCADE,
    url           text NOT NULL,
    ref           text NOT NULL DEFAULT '',
    dir           text NOT NULL DEFAULT '',
    commit        text NOT NULL,
    -- A later commit, waiting for the person.
    update_commit text NOT NULL DEFAULT '',
    skipped       text[] NOT NULL DEFAULT '{}',
    checked_at    timestamptz NOT NULL,
    error         text NOT NULL DEFAULT '',
    created_at    timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT knowledge_source UNIQUE NULLS NOT DISTINCT (kind, project_id, url, ref, dir)
);

CREATE TABLE knowledge_items (
    id         bigserial PRIMARY KEY,
    kind       text NOT NULL CHECK (kind IN ('skill', 'doc')),
    -- NULL when written in uniflow; a source's item is seen where the
    -- source is.
    source_id  bigint REFERENCES knowledge_sources ON DELETE CASCADE,
    project_id bigint REFERENCES projects ON DELETE CASCADE,
    path       text NOT NULL DEFAULT '',
    CHECK (source_id IS NULL OR project_id IS NULL)
);
CREATE UNIQUE INDEX knowledge_item_path ON knowledge_items (source_id, path) WHERE source_id IS NOT NULL;

-- What an item is, and was for the runs that got it. An item that is gone
-- leaves the versions runs got.
CREATE TABLE knowledge_versions (
    id          bigserial PRIMARY KEY,
    item_id     bigint REFERENCES knowledge_items ON DELETE SET NULL,
    kind        text NOT NULL CHECK (kind IN ('skill', 'doc')),
    name        text NOT NULL,
    description text NOT NULL,
    commit      text NOT NULL,
    hash        text NOT NULL,
    size        bigint NOT NULL,
    current     boolean NOT NULL DEFAULT true,
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX knowledge_version_current ON knowledge_versions (item_id) WHERE current;

CREATE TABLE knowledge_files (
    version_id bigint NOT NULL REFERENCES knowledge_versions ON DELETE CASCADE,
    path       text NOT NULL,
    data       bytea NOT NULL,
    executable boolean NOT NULL,
    PRIMARY KEY (version_id, path)
);

-- To a persona in every project, to a project's team, or to a persona in
-- one project.
CREATE TABLE knowledge_assignments (
    id         bigserial PRIMARY KEY,
    item_id    bigint REFERENCES knowledge_items ON DELETE CASCADE,
    source_id  bigint REFERENCES knowledge_sources ON DELETE CASCADE,
    persona    text REFERENCES personas ON UPDATE CASCADE ON DELETE CASCADE,
    project_id bigint REFERENCES projects ON DELETE CASCADE,
    always     boolean NOT NULL DEFAULT false,
    CHECK (num_nonnulls(item_id, source_id) = 1),
    CHECK (num_nonnulls(persona, project_id) > 0),
    CONSTRAINT knowledge_assignment UNIQUE NULLS NOT DISTINCT (item_id, source_id, persona, project_id)
);

-- What each run got, and where it had it.
CREATE TABLE run_knowledge (
    run_id     bigint NOT NULL REFERENCES runs ON DELETE CASCADE,
    path       text NOT NULL,
    version_id bigint NOT NULL REFERENCES knowledge_versions,
    always     boolean NOT NULL,
    PRIMARY KEY (run_id, path)
);
CREATE INDEX run_knowledge_version ON run_knowledge (version_id);
