-- The picture a persona has in the web UI; none shows its Slack emoji.
ALTER TABLE personas ADD COLUMN face text NOT NULL DEFAULT '';

UPDATE personas SET face = name WHERE name IN ('architect', 'engineer', 'reviewer', 'tester');
