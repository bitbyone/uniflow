-- What uniflow itself tells agents, where the person changed it; a text
-- that is not here is as uniflow brings it (ADR 0027). An empty one adds
-- nothing.
CREATE TABLE agent_texts (
    key        text PRIMARY KEY,
    text       text NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);
