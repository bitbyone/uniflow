-- Plans of uniflow's configuration, proposed and applied (ADR 0020).
CREATE TABLE plans (
    id          bigserial PRIMARY KEY,
    spec        jsonb NOT NULL,
    summary     text NOT NULL DEFAULT '',
    state       text NOT NULL,
    by_who      text NOT NULL DEFAULT '',
    task_id     bigint NOT NULL DEFAULT 0,
    run_id      bigint NOT NULL DEFAULT 0,
    question_id bigint NOT NULL DEFAULT 0,
    results     jsonb NOT NULL DEFAULT '[]',
    decided_by  text NOT NULL DEFAULT '',
    created_at  timestamptz NOT NULL DEFAULT now(),
    decided_at  timestamptz
);
CREATE INDEX plans_question ON plans (question_id) WHERE question_id <> 0;
