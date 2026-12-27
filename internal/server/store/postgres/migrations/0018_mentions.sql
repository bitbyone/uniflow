-- Texts mention skills and documents, and documents link to one another
-- (ADR 0030). A folder of documents has a name to be mentioned by, and
-- says when to read it. No document is put whole in a prompt any more.
SET CONSTRAINTS ALL IMMEDIATE;

ALTER TABLE knowledge_sources
    ADD COLUMN name text NOT NULL DEFAULT '',
    ADD COLUMN description text NOT NULL DEFAULT '';

WITH named AS (
    SELECT id, btrim(regexp_replace(regexp_replace(
               CASE WHEN dir IN ('', 'docs') THEN regexp_replace(rtrim(url, '/'), '^.*[/:]', '') ELSE regexp_replace(dir, '^.*/', '') END,
               '\.(git|md)$', ''), '[^A-Za-z0-9._-]+', '-', 'g'), '-.') AS name
    FROM knowledge_sources WHERE kind = 'doc'
), counted AS (
    SELECT id, coalesce(nullif(name, ''), 'docs') AS name, row_number() OVER (PARTITION BY coalesce(nullif(name, ''), 'docs') ORDER BY id) AS n FROM named
)
UPDATE knowledge_sources s SET name = CASE WHEN n = 1 THEN c.name ELSE c.name || '-' || s.id END
FROM counted c WHERE c.id = s.id;

ALTER TABLE knowledge_sources ADD CONSTRAINT source_name CHECK (kind = 'skill' OR name <> '');

-- What a version links to; the documents there are, are read again for it.
ALTER TABLE knowledge_versions ADD COLUMN links text[] NOT NULL DEFAULT '{}';
UPDATE knowledge_sources SET commit = '' WHERE kind = 'doc';

ALTER TABLE blocks DROP COLUMN always;
ALTER TABLE run_knowledge DROP COLUMN always;
