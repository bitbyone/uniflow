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
    name          text NOT NULL,
    slack_channel text NOT NULL DEFAULT '',
    repos         jsonb NOT NULL DEFAULT '[]',
    env           text NOT NULL,
    persona       text NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX projects_slack_channel ON projects (slack_channel) WHERE slack_channel <> '';

-- A worker is a document: it is replaced whole on every report.
CREATE TABLE workers (
    id   text PRIMARY KEY,
    data jsonb NOT NULL
);

CREATE TABLE tasks (
    id              bigserial PRIMARY KEY,
    project_id      bigint NOT NULL REFERENCES projects,
    title           text NOT NULL,
    state           text NOT NULL,
    status_text     text NOT NULL DEFAULT '',
    created_by      text NOT NULL DEFAULT '',
    slack_channel   text NOT NULL DEFAULT '',
    slack_thread_ts text NOT NULL DEFAULT '',
    slack_status_ts text NOT NULL DEFAULT '',
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX tasks_slack_thread ON tasks (slack_channel, slack_thread_ts);

CREATE TABLE attachments (
    id         bigserial PRIMARY KEY,
    task_id    bigint NOT NULL REFERENCES tasks,
    name       text NOT NULL,
    mime       text NOT NULL,
    data       bytea NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE questions (
    id          bigserial PRIMARY KEY,
    task_id     bigint NOT NULL REFERENCES tasks,
    run_id      bigint NOT NULL,
    call_id     text NOT NULL DEFAULT '',
    text        text NOT NULL,
    options     jsonb NOT NULL DEFAULT '[]',
    answer      text NOT NULL DEFAULT '',
    answered_by text NOT NULL DEFAULT '',
    answered_at timestamptz,
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX questions_task ON questions (task_id);

CREATE TABLE messages (
    id            bigserial PRIMARY KEY,
    task_id       bigint NOT NULL REFERENCES tasks,
    author        jsonb NOT NULL,
    text          text NOT NULL,
    attachment_id bigint REFERENCES attachments,
    question_id   bigint REFERENCES questions,
    slack_ts      text NOT NULL DEFAULT '',
    created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX messages_task ON messages (task_id, id);

CREATE TABLE runs (
    id             bigserial PRIMARY KEY,
    task_id        bigint NOT NULL REFERENCES tasks,
    persona        text NOT NULL,
    state          text NOT NULL,
    worker_id      text NOT NULL DEFAULT '',
    agent          text NOT NULL DEFAULT '',
    model          text NOT NULL DEFAULT '',
    effort         text NOT NULL DEFAULT '',
    env            text NOT NULL DEFAULT '',
    token          text NOT NULL DEFAULT '',
    read_cursor    bigint NOT NULL DEFAULT 0,
    summary        text NOT NULL DEFAULT '',
    error          text NOT NULL DEFAULT '',
    attach_command text NOT NULL DEFAULT '',
    created_at     timestamptz NOT NULL DEFAULT now(),
    assigned_at    timestamptz,
    started_at     timestamptz,
    finished_at    timestamptz
);
CREATE INDEX runs_task ON runs (task_id);
CREATE INDEX runs_active ON runs (id) WHERE state IN ('queued', 'assigned', 'running');

CREATE TABLE run_logs (
    id     bigserial PRIMARY KEY,
    run_id bigint NOT NULL REFERENCES runs,
    line   text NOT NULL,
    at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX run_logs_run ON run_logs (run_id, id);
