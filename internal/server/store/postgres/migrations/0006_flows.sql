-- Flows of steps a project sets for its tasks (ADR 0019).
ALTER TABLE tasks ADD COLUMN flow text NOT NULL DEFAULT '';
CREATE TABLE task_flows (
    task_id    bigint PRIMARY KEY REFERENCES tasks,
    name       text NOT NULL,
    source     text NOT NULL,
    state      jsonb NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);
