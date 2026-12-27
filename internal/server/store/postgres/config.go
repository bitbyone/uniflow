package postgres

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/fleet"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
)

// config.Store

func (s *Store) GetSettings(ctx context.Context) (config.Settings, error) {
	var v config.Settings
	var app, bot, user string
	err := s.q(ctx).QueryRow(ctx, `SELECT slack_enabled, slack_app_token, slack_bot_token, slack_user_token, kroki_url, public_url FROM settings`).
		Scan(&v.Slack.Enabled, &app, &bot, &user, &v.KrokiURL, &v.PublicURL)
	if err != nil {
		return v, err
	}
	if v.Slack.AppToken, err = s.open(app, "Slack's app token"); err != nil {
		return v, err
	}
	if v.Slack.BotToken, err = s.open(bot, "Slack's bot token"); err != nil {
		return v, err
	}
	v.Slack.UserToken, err = s.open(user, "Slack's user token")
	return v, err
}

func (s *Store) SaveSettings(ctx context.Context, v config.Settings) error {
	app, err := s.seal(v.Slack.AppToken)
	if err != nil {
		return err
	}
	bot, err := s.seal(v.Slack.BotToken)
	if err != nil {
		return err
	}
	user, err := s.seal(v.Slack.UserToken)
	if err != nil {
		return err
	}
	_, err = s.q(ctx).Exec(ctx, `UPDATE settings SET slack_enabled = $1, slack_app_token = $2, slack_bot_token = $3, kroki_url = $4, public_url = $5, slack_user_token = $6`,
		v.Slack.Enabled, app, bot, v.KrokiURL, v.PublicURL, user)
	return err
}

const personaCols = `name, display_name, icon, coalesce(own_face, face), description, company, agent, model, effort, updated_at`

func scanPersona(r pgx.CollectableRow) (p config.Persona, err error) {
	err = r.Scan(&p.Name, &p.DisplayName, &p.Icon, &p.Face, &p.Description, &p.Company, &p.Agent, &p.Model, &p.Effort, &p.UpdatedAt)
	return p, err
}

func (s *Store) ListPersonas(ctx context.Context) ([]config.Persona, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+personaCols+` FROM personas ORDER BY name`)
	return all(rows, err, scanPersona)
}

func (s *Store) GetPersona(ctx context.Context, name string) (config.Persona, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+personaCols+` FROM personas WHERE name = $1`, name)
	return one(rows, err, scanPersona, "persona", name)
}

func (s *Store) UpsertPersona(ctx context.Context, p config.Persona) error {
	face, own := p.Face, ""
	if config.OwnFace(face) {
		face, own = "", face
	}
	_, err := s.q(ctx).Exec(ctx, `
		INSERT INTO personas (name, display_name, icon, face, description, agent, model, effort, company, own_face)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NULLIF($10::text, ''))
		ON CONFLICT (name) DO UPDATE SET display_name = $2, icon = $3, face = $4, description = $5,
			agent = $6, model = $7, effort = $8, own_face = NULLIF($10::text, ''), updated_at = now()`,
		p.Name, p.DisplayName, p.Icon, face, p.Description, p.Agent, p.Model, p.Effort, p.Company, own)
	return refused(err, "persona "+p.Name)
}

func (s *Store) PutFace(ctx context.Context, hash string, png []byte) error {
	_, err := s.q(ctx).Exec(ctx, `INSERT INTO faces (hash, png) VALUES ($1, $2) ON CONFLICT DO NOTHING`, hash, png)
	return err
}

func (s *Store) GetFace(ctx context.Context, hash string) ([]byte, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT png FROM faces WHERE hash = $1`, hash)
	return one(rows, err, pgx.RowTo[[]byte], "face", hash)
}

func (s *Store) ListFaces(ctx context.Context) ([]string, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT hash FROM faces ORDER BY created_at, hash`)
	return all(rows, err, pgx.RowTo[string])
}

func (s *Store) DeleteFace(ctx context.Context, hash string) error {
	_, err := s.q(ctx).Exec(ctx, `DELETE FROM faces WHERE hash = $1`, hash)
	return err
}

func (s *Store) ListTexts(ctx context.Context) ([]config.ChangedText, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT key, text, updated_at FROM agent_texts ORDER BY key`)
	return all(rows, err, func(r pgx.CollectableRow) (t config.ChangedText, err error) {
		err = r.Scan(&t.Key, &t.Text, &t.UpdatedAt)
		return t, err
	})
}

func (s *Store) PutText(ctx context.Context, key config.TextKey, text string) error {
	_, err := s.q(ctx).Exec(ctx, `
		INSERT INTO agent_texts (key, text) VALUES ($1, $2)
		ON CONFLICT (key) DO UPDATE SET text = $2, updated_at = now()`, key, text)
	return err
}

func (s *Store) DeleteText(ctx context.Context, key config.TextKey) error {
	_, err := s.q(ctx).Exec(ctx, `DELETE FROM agent_texts WHERE key = $1`, key)
	return err
}

func (s *Store) ListApprovers(ctx context.Context) ([]config.Approver, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT slack_user, name FROM approvers ORDER BY name, slack_user`)
	return all(rows, err, func(r pgx.CollectableRow) (a config.Approver, err error) {
		err = r.Scan(&a.SlackUser, &a.Name)
		return a, err
	})
}

func (s *Store) SetApprovers(ctx context.Context, as []config.Approver) error {
	return s.InTx(ctx, func(ctx context.Context) error {
		if _, err := s.q(ctx).Exec(ctx, `DELETE FROM approvers`); err != nil {
			return err
		}
		for _, a := range as {
			if _, err := s.q(ctx).Exec(ctx, `INSERT INTO approvers (slack_user, name) VALUES ($1, $2) ON CONFLICT DO NOTHING`, a.SlackUser, a.Name); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) ListSlackApps(ctx context.Context) ([]config.SlackApp, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT persona, app_id, app_token, bot_token, bot_user, name, face FROM slack_apps ORDER BY persona`)
	return all(rows, err, func(r pgx.CollectableRow) (a config.SlackApp, err error) {
		var app, bot string
		if err := r.Scan(&a.Persona, &a.AppID, &app, &bot, &a.BotUser, &a.Name, &a.Face); err != nil {
			return a, err
		}
		if a.AppToken, err = s.open(app, "the app token of "+a.Persona); err != nil {
			return a, err
		}
		a.BotToken, err = s.open(bot, "the bot token of "+a.Persona)
		return a, err
	})
}

func (s *Store) PutSlackApp(ctx context.Context, a config.SlackApp) error {
	app, err := s.seal(a.AppToken)
	if err != nil {
		return err
	}
	bot, err := s.seal(a.BotToken)
	if err != nil {
		return err
	}
	_, err = s.q(ctx).Exec(ctx, `
		INSERT INTO slack_apps (persona, app_id, app_token, bot_token, bot_user, name, face) VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (persona) DO UPDATE SET app_id = $2, app_token = $3, bot_token = $4, bot_user = $5, name = $6, face = $7`,
		a.Persona, a.AppID, app, bot, a.BotUser, a.Name, a.Face)
	return refused(err, "the Slack app of "+a.Persona)
}

func (s *Store) DeleteSlackApp(ctx context.Context, persona string) error {
	_, err := s.q(ctx).Exec(ctx, `DELETE FROM slack_apps WHERE persona = $1`, persona)
	return err
}

// projects.Store

func (s *Store) CreateProject(ctx context.Context, p *projects.Project) error {
	// A default flow is checked as the transaction commits.
	return refused(s.InTx(ctx, func(ctx context.Context) error {
		err := s.q(ctx).QueryRow(ctx, `
			INSERT INTO projects (name, slack_channel, env, lead, default_flow, room)
			VALUES ($1, NULLIF($2::text, ''), $3, $4, NULLIF($5::text, ''), $6) RETURNING id, created_at`,
			p.Name, p.SlackChannel, p.Env, p.Persona, p.DefaultFlow, p.Room).Scan(&p.ID, &p.CreatedAt)
		if err != nil {
			return refused(err, "project "+p.Name)
		}
		return s.putProjectParts(ctx, *p)
	}), "project "+p.Name)
}

func (s *Store) UpdateProject(ctx context.Context, p projects.Project) error {
	return refused(s.InTx(ctx, func(ctx context.Context) error {
		tag, err := s.q(ctx).Exec(ctx, `
			UPDATE projects SET name = $2, slack_channel = NULLIF($3::text, ''), env = $4, lead = $5,
				default_flow = NULLIF($6::text, '') WHERE id = $1`,
			p.ID, p.Name, p.SlackChannel, p.Env, p.Persona, p.DefaultFlow)
		if err := affected(tag, refused(err, "project "+p.Name), "project", p.ID); err != nil {
			return err
		}
		for _, table := range []string{"project_repos", "project_team", "project_flows"} {
			if _, err := s.q(ctx).Exec(ctx, `DELETE FROM `+table+` WHERE project_id = $1`, p.ID); err != nil {
				return err
			}
		}
		return s.putProjectParts(ctx, p)
	}), "project "+p.Name)
}

// putProjectParts keeps a project's repositories, team and flows, in
// their order.
func (s *Store) putProjectParts(ctx context.Context, p projects.Project) error {
	q := s.q(ctx)
	for i, persona := range teamOf(p) {
		if _, err := q.Exec(ctx, `INSERT INTO project_team (project_id, persona, position, room) VALUES ($1, $2, $3, $4)`,
			p.ID, persona, i, p.Room); err != nil {
			return refused(err, "the team of project "+p.Name)
		}
	}
	return s.putReposAndFlows(ctx, p)
}

// teamOf is a project's team, each once and without the lead.
func teamOf(p projects.Project) []string {
	var out []string
	for _, persona := range p.Team {
		if persona != p.Persona && !slices.Contains(out, persona) {
			out = append(out, persona)
		}
	}
	return out
}

func (s *Store) putReposAndFlows(ctx context.Context, p projects.Project) error {
	q := s.q(ctx)
	for i, r := range p.Repos {
		if _, err := q.Exec(ctx, `INSERT INTO project_repos (project_id, position, url, base_branch) VALUES ($1, $2, $3, $4)`,
			p.ID, i, r.URL, r.BaseBranch); err != nil {
			return err
		}
	}
	for i, f := range p.Flows {
		if _, err := q.Exec(ctx, `INSERT INTO project_flows (project_id, name, position, source) VALUES ($1, $2, $3, $4)`,
			p.ID, f.Name, i, f.Source); err != nil {
			return refused(err, "flow "+f.Name)
		}
	}
	return nil
}

func (s *Store) GetProject(ctx context.Context, id int64) (projects.Project, error) {
	ps, err := s.projects(ctx, `WHERE id = $1`, id)
	if err == nil && len(ps) == 0 {
		err = fmt.Errorf("project %d: %w", id, core.ErrNotFound)
	}
	if err != nil {
		return projects.Project{}, err
	}
	return ps[0], nil
}

func (s *Store) ListProjects(ctx context.Context) ([]projects.Project, error) {
	return s.projects(ctx, ``)
}

func (s *Store) ProjectBySlackChannel(ctx context.Context, channel string) (projects.Project, error) {
	ps, err := s.projects(ctx, `WHERE slack_channel = $1`, channel)
	if err == nil && len(ps) == 0 {
		err = fmt.Errorf("project of channel %s: %w", channel, core.ErrNotFound)
	}
	if err != nil {
		return projects.Project{}, err
	}
	return ps[0], nil
}

// projects reads the projects a condition picks, each
// with its repositories, team and flows.
func (s *Store) projects(ctx context.Context, where string, args ...any) ([]projects.Project, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT id, name, coalesce(slack_channel, ''), env, lead, coalesce(default_flow, ''), room, created_at
		FROM projects `+where+` ORDER BY id`, args...)
	ps, err := all(rows, err, func(r pgx.CollectableRow) (p projects.Project, err error) {
		err = r.Scan(&p.ID, &p.Name, &p.SlackChannel, &p.Env, &p.Persona, &p.DefaultFlow, &p.Room, &p.CreatedAt)
		p.Repos, p.Team, p.Flows = []projects.Repo{}, []string{}, []projects.Flow{}
		return p, err
	})
	if err != nil || len(ps) == 0 {
		return ps, err
	}
	at := map[int64]*projects.Project{}
	ids := make([]int64, len(ps))
	for i := range ps {
		at[ps[i].ID], ids[i] = &ps[i], ps[i].ID
	}
	q := s.q(ctx)
	if err := each(ctx, q, `SELECT project_id, url, base_branch FROM project_repos WHERE project_id = ANY($1) ORDER BY project_id, position`, ids,
		func(r pgx.Rows) error {
			var id int64
			var repo projects.Repo
			err := r.Scan(&id, &repo.URL, &repo.BaseBranch)
			at[id].Repos = append(at[id].Repos, repo)
			return err
		}); err != nil {
		return nil, err
	}
	if err := each(ctx, q, `SELECT project_id, persona FROM project_team WHERE project_id = ANY($1) ORDER BY project_id, position`, ids,
		func(r pgx.Rows) error {
			var id int64
			var persona string
			err := r.Scan(&id, &persona)
			at[id].Team = append(at[id].Team, persona)
			return err
		}); err != nil {
		return nil, err
	}
	err = each(ctx, q, `SELECT project_id, name, source FROM project_flows WHERE project_id = ANY($1) ORDER BY project_id, position`, ids,
		func(r pgx.Rows) error {
			var id int64
			var f projects.Flow
			err := r.Scan(&id, &f.Name, &f.Source)
			at[id].Flows = append(at[id].Flows, f)
			return err
		})
	return ps, err
}

// each scans each row a query reads.
func each(ctx context.Context, q querier, sql string, arg any, scan func(pgx.Rows) error) error {
	rows, err := q.Query(ctx, sql, arg)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		if err := scan(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}

// fleet.Store

const workerCols = `id, hostname, approved, secret_hash, runner, slots, mcp_listen, mcp_public_url, heartbeat_seconds,
	demo_step_millis, registered_at`

func scanWorker(r pgx.CollectableRow) (w fleet.Worker, err error) {
	st := &w.Settings
	err = r.Scan(&w.ID, &w.Hostname, &w.Approved, &w.SecretHash, &st.Runner, &st.Slots, &st.MCPListen, &st.MCPPublicURL,
		&st.HeartbeatSeconds, &st.DemoStepMillis, &w.RegisteredAt)
	return w, err
}

func (s *Store) UpsertWorker(ctx context.Context, w fleet.Worker) error {
	st := w.Settings
	if w.RegisteredAt.IsZero() {
		w.RegisteredAt = time.Now()
	}
	_, err := s.q(ctx).Exec(ctx, `
		INSERT INTO workers (`+workerCols+`) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (id) DO UPDATE SET hostname = $2, approved = $3, secret_hash = $4, runner = $5, slots = $6,
			mcp_listen = $7, mcp_public_url = $8, heartbeat_seconds = $9, demo_step_millis = $10`,
		w.ID, w.Hostname, w.Approved, w.SecretHash, st.Runner, st.Slots, st.MCPListen, st.MCPPublicURL,
		st.HeartbeatSeconds, st.DemoStepMillis, w.RegisteredAt)
	return err
}

func (s *Store) GetWorker(ctx context.Context, id string) (fleet.Worker, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+workerCols+` FROM workers WHERE id = $1`, id)
	return one(rows, err, scanWorker, "worker", id)
}

func (s *Store) ListWorkers(ctx context.Context) ([]fleet.Worker, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+workerCols+` FROM workers ORDER BY id`)
	return all(rows, err, scanWorker)
}

func (s *Store) DeleteWorker(ctx context.Context, id string) error {
	tag, err := s.q(ctx).Exec(ctx, `DELETE FROM workers WHERE id = $1`, id)
	return affected(tag, err, "worker", id)
}

// fleet.TokenStore

func (s *Store) ListTokens(ctx context.Context) ([]fleet.Token, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT service, env, value, version, updated_at FROM tokens ORDER BY service, env`)
	ts, err := all(rows, err, func(r pgx.CollectableRow) (t fleet.Token, err error) {
		err = r.Scan(&t.Service, &t.Env, &t.Value, &t.Version, &t.UpdatedAt)
		return t, err
	})
	for i := range ts {
		if err != nil {
			break
		}
		ts[i].Value, err = s.open(ts[i].Value, "the "+ts[i].Key()+" token")
	}
	return ts, err
}

func (s *Store) PutToken(ctx context.Context, t fleet.Token) error {
	value, err := s.seal(t.Value)
	if err != nil {
		return err
	}
	if t.UpdatedAt.IsZero() {
		t.UpdatedAt = time.Now()
	}
	_, err = s.q(ctx).Exec(ctx, `
		INSERT INTO tokens (service, env, value, version, updated_at) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (service, env) DO UPDATE SET value = $3, version = $4, updated_at = $5`,
		t.Service, t.Env, value, t.Version, t.UpdatedAt)
	return err
}

func (s *Store) DeleteToken(ctx context.Context, t protocol.Token) error {
	_, err := s.q(ctx).Exec(ctx, `DELETE FROM tokens WHERE service = $1 AND env = $2`, t.Service, t.Env)
	return err
}

// Secrets are sealed in the database.

func (s *Store) seal(value string) (string, error) {
	if value == "" {
		return "", nil
	}
	if s.box == nil {
		return "", errors.New("the database keeps no secret without its key")
	}
	return s.box.Seal(value), nil
}

func (s *Store) open(value, what string) (string, error) {
	if value == "" {
		return "", nil
	}
	if s.box == nil {
		return "", fmt.Errorf("%s: the database has no key to open it", what)
	}
	v, err := s.box.Open(value)
	if err != nil {
		return "", fmt.Errorf("%s: %w", what, err)
	}
	return v, nil
}

// refused says why the database refused a change of the configuration:
// a name taken, or a reference to what is not there.
func refused(err error, what string) error {
	var pg *pgconn.PgError
	if !errors.As(err, &pg) {
		return err
	}
	switch pg.Code {
	case "23505":
		return fmt.Errorf("%s: %s is taken already: %w", what, pg.ConstraintName, core.ErrConflict)
	case "23503":
		return fmt.Errorf("%s: %s refers to what is not there: %w", what, pg.ConstraintName, core.ErrInvalid)
	}
	return err
}
