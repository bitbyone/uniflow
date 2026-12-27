-- Pictures the person uploaded for personas (ADR 0031), named by their
-- hash. A persona has one of those or one uniflow brings, not both.
CREATE TABLE faces (
    hash       text PRIMARY KEY CHECK (hash ~ '^[0-9a-f]{64}$'),
    png        bytea NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE personas
    ADD COLUMN own_face text REFERENCES faces (hash),
    ADD CONSTRAINT one_face CHECK (own_face IS NULL OR face = '');

-- Where the internet reaches uniflow's faces, as Slack has to.
ALTER TABLE settings ADD COLUMN public_url text NOT NULL DEFAULT '';
