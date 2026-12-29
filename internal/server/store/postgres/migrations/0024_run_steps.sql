-- What a run's start came to, and when (ADR 0037).
ALTER TABLE runs ADD COLUMN steps jsonb NOT NULL DEFAULT '[]';
