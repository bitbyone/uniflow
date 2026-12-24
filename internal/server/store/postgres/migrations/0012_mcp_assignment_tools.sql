-- An assignment gives all the tools the person allows of its server, or
-- only some of them (ADR 0024).
ALTER TABLE mcp_assignments
    -- Kept apart from the tools: one whose tools are all gone gives none.
    ADD only_some boolean NOT NULL DEFAULT false,
    ADD CONSTRAINT mcp_assignment_server UNIQUE (id, server_id);

CREATE TABLE mcp_assignment_tools (
    assignment_id bigint NOT NULL,
    server_id     bigint NOT NULL,
    tool          text NOT NULL,
    PRIMARY KEY (assignment_id, tool),
    FOREIGN KEY (assignment_id, server_id) REFERENCES mcp_assignments (id, server_id) ON DELETE CASCADE,
    FOREIGN KEY (server_id, tool) REFERENCES mcp_tools (server_id, name) ON DELETE CASCADE
);
CREATE INDEX mcp_assignment_tools_tool ON mcp_assignment_tools (server_id, tool);
