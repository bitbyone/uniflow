-- What was called a task is a conversation: a thread (ADR 0036).
ALTER TABLE tasks RENAME TO threads;
ALTER TABLE threads RENAME COLUMN from_task_id TO from_thread_id;
ALTER TABLE messages RENAME COLUMN task_id TO thread_id;
ALTER TABLE questions RENAME COLUMN task_id TO thread_id;
ALTER TABLE attachments RENAME COLUMN task_id TO thread_id;
ALTER TABLE runs RENAME COLUMN task_id TO thread_id;
ALTER TABLE plans RENAME COLUMN task_id TO thread_id;
ALTER TABLE task_events RENAME TO thread_events;
ALTER TABLE thread_events RENAME COLUMN task_id TO thread_id;
ALTER TABLE task_flows RENAME TO thread_flows;
ALTER TABLE thread_flows RENAME COLUMN task_id TO thread_id;

-- Their constraints, indexes and sequences are named after them.
DO $$
DECLARE x record;
BEGIN
    FOR x IN SELECT conrelid::regclass AS at, conname AS name FROM pg_constraint
        WHERE connamespace = current_schema()::regnamespace AND conname LIKE '%task%' LOOP
        EXECUTE format('ALTER TABLE %s RENAME CONSTRAINT %I TO %I', x.at, x.name, replace(x.name, 'task', 'thread'));
    END LOOP;
    FOR x IN SELECT relname AS name, relkind AS kind FROM pg_class
        WHERE relnamespace = current_schema()::regnamespace AND relkind IN ('i', 'S') AND relname LIKE '%task%' LOOP
        EXECUTE format('ALTER %s %I RENAME TO %I', CASE x.kind WHEN 'S' THEN 'SEQUENCE' ELSE 'INDEX' END, x.name, replace(x.name, 'task', 'thread'));
    END LOOP;
END $$;

-- A thread works on the branch of its number; those there are have pushed
-- theirs under its old name.
ALTER TABLE threads ADD COLUMN branch text NOT NULL DEFAULT '';
UPDATE threads SET branch = 'uniflow/task-' || id;

UPDATE thread_events SET kind = 'thread.state' WHERE kind = 'task.state';
UPDATE plans SET spec = replace(spec::text, '"uniflow.task/v1"', '"uniflow.thread/v1"')::jsonb,
    results = replace(results::text, '"uniflow.task/v1"', '"uniflow.thread/v1"')::jsonb
    WHERE spec::text LIKE '%"uniflow.task/v1"%' OR results::text LIKE '%"uniflow.task/v1"%';
UPDATE agent_texts SET key = 'asked' WHERE key = 'task';
UPDATE agent_texts SET text = replace(text, '.TaskID', '.ThreadID') WHERE text LIKE '%.TaskID%';
