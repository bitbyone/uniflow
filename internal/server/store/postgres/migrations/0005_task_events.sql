-- A task's steps as they went: who did what, to whom, when.
CREATE TABLE task_events (
    id         bigserial PRIMARY KEY,
    task_id    bigint NOT NULL REFERENCES tasks,
    run_id     bigint NOT NULL DEFAULT 0,
    at         timestamptz NOT NULL DEFAULT now(),
    kind       text NOT NULL,
    actor      text NOT NULL DEFAULT '',
    actor_kind text NOT NULL DEFAULT '',
    target     text NOT NULL DEFAULT '',
    summary    text NOT NULL DEFAULT '',
    data       jsonb
);
CREATE INDEX task_events_task ON task_events (task_id, id);
