-- What a persona is told only in one project, after its own instructions,
-- and how much uniflow gave each run at its start (ADR 0025).
CREATE TABLE project_instructions (
    project_id bigint NOT NULL REFERENCES projects ON DELETE CASCADE,
    persona    text NOT NULL REFERENCES personas ON UPDATE CASCADE ON DELETE CASCADE,
    text       text NOT NULL CHECK (text <> ''),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (project_id, persona)
);
CREATE INDEX project_instructions_persona ON project_instructions (persona);

ALTER TABLE runs ADD COLUMN given_tokens bigint NOT NULL DEFAULT 0;
