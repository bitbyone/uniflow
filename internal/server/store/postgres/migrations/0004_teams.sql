-- A project's team works a task, led by one persona (ADR 0017).
ALTER TABLE tasks ADD COLUMN lead text NOT NULL DEFAULT '';
ALTER TABLE messages ADD COLUMN to_persona text NOT NULL DEFAULT '';
ALTER TABLE messages ADD COLUMN kind text NOT NULL DEFAULT '';
