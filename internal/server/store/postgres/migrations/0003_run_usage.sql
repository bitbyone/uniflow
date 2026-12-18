-- What a run used, as its agent reports it over ACP (ADR 0012).
ALTER TABLE runs ADD COLUMN usage jsonb NOT NULL DEFAULT '{}';
