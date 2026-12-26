package postgres

import (
	"context"

	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/fleet"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
)

// Configuration is uniflow's configuration as it was kept before
// PostgreSQL held it, to import.
type Configuration struct {
	Settings config.Settings
	Personas []config.Persona
	// Instructions are the template each persona was told, by its name,
	// which a later migration makes a block (ADR 0028).
	Instructions map[string]string
	// Projects keep their ids, which tasks refer to; NextProjectID is the
	// least a new one may take, so that none is used again.
	Projects      []projects.Project
	NextProjectID int64
	Workers       []fleet.Worker
	Tokens        []fleet.Token
}

// Restore keeps a configuration as it was, ids and times with it, in the
// tables as they were when uniflow moved to PostgreSQL.
func (s *Store) Restore(ctx context.Context, c Configuration) error {
	return s.InTx(ctx, func(ctx context.Context) error {
		q := s.q(ctx)
		if err := s.SaveSettings(ctx, c.Settings); err != nil {
			return err
		}
		for _, p := range c.Personas {
			if _, err := q.Exec(ctx, `
				INSERT INTO personas (name, display_name, icon, description, agent, model, effort, updated_at, prompt_template)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
				p.Name, p.DisplayName, p.Icon, p.Description, p.Agent, p.Model, p.Effort, p.UpdatedAt, c.Instructions[p.Name]); err != nil {
				return refused(err, "persona "+p.Name)
			}
		}
		for _, p := range c.Projects {
			if _, err := q.Exec(ctx, `
				INSERT INTO projects (id, name, slack_channel, env, lead, default_flow, operator, created_at)
				VALUES ($1, $2, NULLIF($3::text, ''), $4, $5, NULLIF($6::text, ''), $7, $8)`,
				p.ID, p.Name, p.SlackChannel, p.Env, p.Persona, p.DefaultFlow, p.Operator, p.CreatedAt); err != nil {
				return refused(err, "project "+p.Name)
			}
			if err := s.putProjectParts(ctx, p); err != nil {
				return err
			}
		}
		if _, err := q.Exec(ctx, `
			SELECT setval(pg_get_serial_sequence('projects', 'id'), greatest($1, (SELECT coalesce(max(id), 0) FROM projects) + 1), false)`,
			max(c.NextProjectID, 1)); err != nil {
			return err
		}
		for _, w := range c.Workers {
			if err := s.UpsertWorker(ctx, w); err != nil {
				return err
			}
		}
		for _, t := range c.Tokens {
			if err := s.PutToken(ctx, t); err != nil {
				return err
			}
		}
		return nil
	})
}
