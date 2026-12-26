-- Company agents work in rooms, outside projects (ADR 0029). A room is
-- kept as a project is, with a channel, a lead, a team and blocks of its
-- own, but has no repositories or flows. What was the control project is
-- a project like any other.
-- A default flow is checked as the transaction ends, which may have
-- imported projects; the table cannot change before that.
SET CONSTRAINTS ALL IMMEDIATE;

ALTER TABLE personas ADD COLUMN company boolean NOT NULL DEFAULT false,
    ADD CONSTRAINT persona_kind UNIQUE (name, company);

ALTER TABLE projects DROP COLUMN operator,
    ADD COLUMN room boolean NOT NULL DEFAULT false,
    ADD CONSTRAINT project_kind UNIQUE (id, room),
    -- Company agents lead rooms only, the others projects only.
    ADD CONSTRAINT lead_fits FOREIGN KEY (lead, room) REFERENCES personas (name, company);

ALTER TABLE project_team ADD COLUMN room boolean NOT NULL DEFAULT false,
    ADD CONSTRAINT team_of FOREIGN KEY (project_id, room) REFERENCES projects (id, room) ON DELETE CASCADE,
    ADD CONSTRAINT team_fits FOREIGN KEY (persona, room) REFERENCES personas (name, company);

-- The room's task a project's was started from, which hears how it ends.
ALTER TABLE tasks ADD COLUMN from_task_id bigint REFERENCES tasks;

-- Who may apply a plan from Slack; anyone, while it names no one.
CREATE TABLE approvers (
    slack_user text PRIMARY KEY,
    name       text NOT NULL
);

-- What the control project's agents were told is now said otherwise.
DELETE FROM agent_texts WHERE key = 'operator';
