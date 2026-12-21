-- The state refers to the configuration it was made by, now beside it
-- (ADR 0021). What referred to nothing by '' or 0 is NULL.
ALTER TABLE tasks ADD FOREIGN KEY (project_id) REFERENCES projects;
ALTER TABLE tasks ALTER COLUMN lead DROP NOT NULL, ALTER COLUMN lead DROP DEFAULT;
UPDATE tasks SET lead = NULL WHERE lead = '';
ALTER TABLE tasks ADD FOREIGN KEY (lead) REFERENCES personas ON UPDATE CASCADE;

ALTER TABLE messages ALTER COLUMN to_persona DROP NOT NULL, ALTER COLUMN to_persona DROP DEFAULT;
UPDATE messages SET to_persona = NULL WHERE to_persona = '';
ALTER TABLE messages ADD FOREIGN KEY (to_persona) REFERENCES personas ON UPDATE CASCADE;

ALTER TABLE runs ADD FOREIGN KEY (persona) REFERENCES personas ON UPDATE CASCADE;
ALTER TABLE runs ALTER COLUMN worker_id DROP NOT NULL, ALTER COLUMN worker_id DROP DEFAULT;
UPDATE runs SET worker_id = NULL WHERE worker_id = '';
-- A worker removed leaves its runs, which no longer say where they ran.
ALTER TABLE runs ADD FOREIGN KEY (worker_id) REFERENCES workers ON DELETE SET NULL;

-- A flow's own questions belong to no run.
ALTER TABLE questions ALTER COLUMN run_id DROP NOT NULL;
UPDATE questions SET run_id = NULL WHERE run_id = 0;
ALTER TABLE questions ADD FOREIGN KEY (run_id) REFERENCES runs;

ALTER TABLE task_events ALTER COLUMN run_id DROP NOT NULL, ALTER COLUMN run_id DROP DEFAULT;
UPDATE task_events SET run_id = NULL WHERE run_id = 0;
ALTER TABLE task_events ADD FOREIGN KEY (run_id) REFERENCES runs;

ALTER TABLE plans ALTER COLUMN task_id DROP NOT NULL, ALTER COLUMN task_id DROP DEFAULT,
    ALTER COLUMN run_id DROP NOT NULL, ALTER COLUMN run_id DROP DEFAULT,
    ALTER COLUMN question_id DROP NOT NULL, ALTER COLUMN question_id DROP DEFAULT;
UPDATE plans SET task_id = NULLIF(task_id, 0), run_id = NULLIF(run_id, 0), question_id = NULLIF(question_id, 0);
ALTER TABLE plans ADD FOREIGN KEY (task_id) REFERENCES tasks,
    ADD FOREIGN KEY (run_id) REFERENCES runs,
    ADD FOREIGN KEY (question_id) REFERENCES questions;
DROP INDEX plans_question;
CREATE INDEX plans_question ON plans (question_id) WHERE question_id IS NOT NULL;
