-- Configuration moved to the config store (ADR 0006); PostgreSQL keeps state.
ALTER TABLE tasks DROP CONSTRAINT IF EXISTS tasks_project_id_fkey;
DROP TABLE personas;
DROP TABLE projects;
DROP TABLE workers;
