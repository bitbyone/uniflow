package postgres

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"

	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/fleet"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/core/runs"
	"github.com/bitbyone/uniflow/internal/server/core/tasks"
)

// config.Store

const personaCols = `name, display_name, icon, description, prompt_template, agent, model, effort, updated_at`

func scanPersona(r pgx.CollectableRow) (p config.Persona, err error) {
	err = r.Scan(&p.Name, &p.DisplayName, &p.Icon, &p.Description, &p.PromptTemplate, &p.Agent, &p.Model, &p.Effort, &p.UpdatedAt)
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
	_, err := s.q(ctx).Exec(ctx, `
		INSERT INTO personas (name, display_name, icon, description, prompt_template, agent, model, effort, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, now())
		ON CONFLICT (name) DO UPDATE SET display_name = $2, icon = $3, description = $4,
			prompt_template = $5, agent = $6, model = $7, effort = $8, updated_at = now()`,
		p.Name, p.DisplayName, p.Icon, p.Description, p.PromptTemplate, p.Agent, p.Model, p.Effort)
	return err
}

// projects.Store

const projectCols = `id, name, slack_channel, repos, env, persona, created_at`

func scanProject(r pgx.CollectableRow) (p projects.Project, err error) {
	err = r.Scan(&p.ID, &p.Name, &p.SlackChannel, &p.Repos, &p.Env, &p.Persona, &p.CreatedAt)
	return p, err
}

func (s *Store) CreateProject(ctx context.Context, p *projects.Project) error {
	return s.q(ctx).QueryRow(ctx, `
		INSERT INTO projects (name, slack_channel, repos, env, persona) VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at`, p.Name, p.SlackChannel, repos(p.Repos), p.Env, p.Persona).Scan(&p.ID, &p.CreatedAt)
}

func (s *Store) UpdateProject(ctx context.Context, p projects.Project) error {
	tag, err := s.q(ctx).Exec(ctx, `UPDATE projects SET name = $2, slack_channel = $3, repos = $4, env = $5, persona = $6 WHERE id = $1`,
		p.ID, p.Name, p.SlackChannel, repos(p.Repos), p.Env, p.Persona)
	return affected(tag, err, "project", p.ID)
}

func repos(r []projects.Repo) []projects.Repo {
	if r == nil {
		return []projects.Repo{}
	}
	return r
}

func (s *Store) GetProject(ctx context.Context, id int64) (projects.Project, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+projectCols+` FROM projects WHERE id = $1`, id)
	return one(rows, err, scanProject, "project", id)
}

func (s *Store) ListProjects(ctx context.Context) ([]projects.Project, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+projectCols+` FROM projects ORDER BY id`)
	return all(rows, err, scanProject)
}

func (s *Store) ProjectBySlackChannel(ctx context.Context, channel string) (projects.Project, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+projectCols+` FROM projects WHERE slack_channel = $1 AND $1 <> ''`, channel)
	return one(rows, err, scanProject, "project of channel", channel)
}

// fleet.Store

func scanWorker(r pgx.CollectableRow) (w fleet.Worker, err error) {
	var data []byte
	if err = r.Scan(&data); err == nil {
		err = json.Unmarshal(data, &w)
	}
	return w, err
}

func (s *Store) UpsertWorker(ctx context.Context, w fleet.Worker) error {
	data, err := json.Marshal(w)
	if err != nil {
		return err
	}
	_, err = s.q(ctx).Exec(ctx, `INSERT INTO workers (id, data) VALUES ($1, $2) ON CONFLICT (id) DO UPDATE SET data = $2`, w.ID, data)
	return err
}

func (s *Store) GetWorker(ctx context.Context, id string) (fleet.Worker, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT data FROM workers WHERE id = $1`, id)
	return one(rows, err, scanWorker, "worker", id)
}

func (s *Store) ListWorkers(ctx context.Context) ([]fleet.Worker, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT data FROM workers ORDER BY id`)
	return all(rows, err, scanWorker)
}

// tasks.Store

const taskCols = `id, project_id, title, state, status_text, created_by, slack_channel, slack_thread_ts, slack_status_ts, created_at, updated_at`

func scanTask(r pgx.CollectableRow) (t tasks.Task, err error) {
	err = r.Scan(&t.ID, &t.ProjectID, &t.Title, &t.State, &t.StatusText, &t.CreatedBy, &t.SlackChannel, &t.SlackThreadTS, &t.SlackStatusTS, &t.CreatedAt, &t.UpdatedAt)
	return t, err
}

func (s *Store) CreateTask(ctx context.Context, t *tasks.Task) error {
	return s.q(ctx).QueryRow(ctx, `
		INSERT INTO tasks (project_id, title, state, status_text, created_by, slack_channel, slack_thread_ts, slack_status_ts)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id, created_at, updated_at`,
		t.ProjectID, t.Title, t.State, t.StatusText, t.CreatedBy, t.SlackChannel, t.SlackThreadTS, t.SlackStatusTS,
	).Scan(&t.ID, &t.CreatedAt, &t.UpdatedAt)
}

func (s *Store) GetTask(ctx context.Context, id int64) (tasks.Task, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+taskCols+` FROM tasks WHERE id = $1`, id)
	return one(rows, err, scanTask, "task", id)
}

func (s *Store) LockTask(ctx context.Context, id int64) (tasks.Task, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+taskCols+` FROM tasks WHERE id = $1 FOR UPDATE`, id)
	return one(rows, err, scanTask, "task", id)
}

func (s *Store) UpdateTask(ctx context.Context, t tasks.Task) error {
	tag, err := s.q(ctx).Exec(ctx, `
		UPDATE tasks SET title = $2, state = $3, status_text = $4, slack_channel = $5, slack_thread_ts = $6,
			slack_status_ts = $7, updated_at = now() WHERE id = $1`,
		t.ID, t.Title, t.State, t.StatusText, t.SlackChannel, t.SlackThreadTS, t.SlackStatusTS)
	return affected(tag, err, "task", t.ID)
}

func (s *Store) ListTasks(ctx context.Context, f tasks.Filter) ([]tasks.Task, error) {
	limit := f.Limit
	if limit <= 0 {
		limit = 1000
	}
	rows, err := s.q(ctx).Query(ctx, `SELECT `+taskCols+` FROM tasks WHERE $1 = 0 OR project_id = $1 ORDER BY id DESC LIMIT $2`, f.ProjectID, limit)
	return all(rows, err, scanTask)
}

func (s *Store) TaskBySlackThread(ctx context.Context, channel, threadTS string) (tasks.Task, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+taskCols+` FROM tasks WHERE slack_channel = $1 AND slack_thread_ts = $2 AND $2 <> ''`, channel, threadTS)
	return one(rows, err, scanTask, "task of thread", channel+"/"+threadTS)
}

const messageCols = `id, task_id, author, text, attachment_id, question_id, slack_ts, created_at`

func scanMessage(r pgx.CollectableRow) (m tasks.Message, err error) {
	err = r.Scan(&m.ID, &m.TaskID, &m.Author, &m.Text, &m.AttachmentID, &m.QuestionID, &m.SlackTS, &m.CreatedAt)
	return m, err
}

func (s *Store) CreateMessage(ctx context.Context, m *tasks.Message) error {
	return s.q(ctx).QueryRow(ctx, `
		INSERT INTO messages (task_id, author, text, attachment_id, question_id, slack_ts) VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at`, m.TaskID, m.Author, m.Text, m.AttachmentID, m.QuestionID, m.SlackTS).Scan(&m.ID, &m.CreatedAt)
}

func (s *Store) GetMessage(ctx context.Context, id int64) (tasks.Message, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+messageCols+` FROM messages WHERE id = $1`, id)
	return one(rows, err, scanMessage, "message", id)
}

func (s *Store) UpdateMessage(ctx context.Context, m tasks.Message) error {
	tag, err := s.q(ctx).Exec(ctx, `UPDATE messages SET text = $2, slack_ts = $3 WHERE id = $1`, m.ID, m.Text, m.SlackTS)
	return affected(tag, err, "message", m.ID)
}

func (s *Store) ListMessages(ctx context.Context, taskID, afterID int64) ([]tasks.Message, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+messageCols+` FROM messages WHERE task_id = $1 AND id > $2 ORDER BY id`, taskID, afterID)
	return all(rows, err, scanMessage)
}

const questionCols = `id, task_id, run_id, call_id, text, options, answer, answered_by, answered_at, created_at`

func scanQuestion(r pgx.CollectableRow) (q tasks.Question, err error) {
	err = r.Scan(&q.ID, &q.TaskID, &q.RunID, &q.CallID, &q.Text, &q.Options, &q.Answer, &q.AnsweredBy, &q.AnsweredAt, &q.CreatedAt)
	return q, err
}

func (s *Store) CreateQuestion(ctx context.Context, q *tasks.Question) error {
	opts := q.Options
	if opts == nil {
		opts = []string{}
	}
	return s.q(ctx).QueryRow(ctx, `
		INSERT INTO questions (task_id, run_id, call_id, text, options) VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at`, q.TaskID, q.RunID, q.CallID, q.Text, opts).Scan(&q.ID, &q.CreatedAt)
}

func (s *Store) LockQuestion(ctx context.Context, id int64) (tasks.Question, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+questionCols+` FROM questions WHERE id = $1 FOR UPDATE`, id)
	return one(rows, err, scanQuestion, "question", id)
}

func (s *Store) UpdateQuestion(ctx context.Context, q tasks.Question) error {
	tag, err := s.q(ctx).Exec(ctx, `UPDATE questions SET answer = $2, answered_by = $3, answered_at = $4 WHERE id = $1`,
		q.ID, q.Answer, q.AnsweredBy, q.AnsweredAt)
	return affected(tag, err, "question", q.ID)
}

func (s *Store) ListQuestions(ctx context.Context, taskID int64) ([]tasks.Question, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+questionCols+` FROM questions WHERE task_id = $1 ORDER BY id`, taskID)
	return all(rows, err, scanQuestion)
}

func (s *Store) CreateAttachment(ctx context.Context, a *tasks.Attachment) error {
	return s.q(ctx).QueryRow(ctx, `INSERT INTO attachments (task_id, name, mime, data) VALUES ($1, $2, $3, $4) RETURNING id`,
		a.TaskID, a.Name, a.MIME, a.Data).Scan(&a.ID)
}

func (s *Store) GetAttachment(ctx context.Context, id int64) (tasks.Attachment, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT id, task_id, name, mime, data FROM attachments WHERE id = $1`, id)
	return one(rows, err, func(r pgx.CollectableRow) (a tasks.Attachment, err error) {
		err = r.Scan(&a.ID, &a.TaskID, &a.Name, &a.MIME, &a.Data)
		return a, err
	}, "attachment", id)
}

// runs.Store

const runCols = `id, task_id, persona, state, worker_id, agent, model, effort, env, token, read_cursor, summary, error,
	attach_command, created_at, assigned_at, started_at, finished_at`

func scanRun(r pgx.CollectableRow) (x runs.Run, err error) {
	err = r.Scan(&x.ID, &x.TaskID, &x.Persona, &x.State, &x.WorkerID, &x.Agent, &x.Model, &x.Effort, &x.Env, &x.Token,
		&x.ReadCursor, &x.Summary, &x.Error, &x.AttachCommand, &x.CreatedAt, &x.AssignedAt, &x.StartedAt, &x.FinishedAt)
	return x, err
}

func (s *Store) CreateRun(ctx context.Context, r *runs.Run) error {
	return s.q(ctx).QueryRow(ctx, `
		INSERT INTO runs (task_id, persona, state, agent, model, effort, env) VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at`, r.TaskID, r.Persona, r.State, r.Agent, r.Model, r.Effort, r.Env).Scan(&r.ID, &r.CreatedAt)
}

func (s *Store) GetRun(ctx context.Context, id int64) (runs.Run, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+runCols+` FROM runs WHERE id = $1`, id)
	return one(rows, err, scanRun, "run", id)
}

func (s *Store) LockRun(ctx context.Context, id int64) (runs.Run, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+runCols+` FROM runs WHERE id = $1 FOR UPDATE`, id)
	return one(rows, err, scanRun, "run", id)
}

func (s *Store) UpdateRun(ctx context.Context, r runs.Run) error {
	tag, err := s.q(ctx).Exec(ctx, `
		UPDATE runs SET state = $2, worker_id = $3, agent = $4, model = $5, effort = $6, env = $7, token = $8,
			read_cursor = $9, summary = $10, error = $11, attach_command = $12, assigned_at = $13, started_at = $14,
			finished_at = $15 WHERE id = $1`,
		r.ID, r.State, r.WorkerID, r.Agent, r.Model, r.Effort, r.Env, r.Token, r.ReadCursor, r.Summary, r.Error,
		r.AttachCommand, r.AssignedAt, r.StartedAt, r.FinishedAt)
	return affected(tag, err, "run", r.ID)
}

func (s *Store) ListRuns(ctx context.Context, taskID int64) ([]runs.Run, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+runCols+` FROM runs WHERE task_id = $1 ORDER BY id`, taskID)
	return all(rows, err, scanRun)
}

func (s *Store) LockQueuedRuns(ctx context.Context, limit int) ([]runs.Run, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+runCols+` FROM runs WHERE state = 'queued' ORDER BY id LIMIT $1 FOR UPDATE SKIP LOCKED`, limit)
	return all(rows, err, scanRun)
}

func (s *Store) ActiveRuns(ctx context.Context) ([]runs.Run, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+runCols+` FROM runs WHERE state IN ('queued', 'assigned', 'running') ORDER BY id`)
	return all(rows, err, scanRun)
}

func (s *Store) AppendLogs(ctx context.Context, runID int64, lines []string) error {
	_, err := s.q(ctx).Exec(ctx, `INSERT INTO run_logs (run_id, line) SELECT $1, unnest($2::text[])`, runID, lines)
	return err
}

func (s *Store) ListLogs(ctx context.Context, runID, afterID int64, limit int) ([]runs.LogLine, error) {
	if limit <= 0 {
		limit = 1000
	}
	rows, err := s.q(ctx).Query(ctx, `
		SELECT id, run_id, line, at FROM (
			SELECT id, run_id, line, at FROM run_logs WHERE run_id = $1 AND id > $2 ORDER BY id DESC LIMIT $3
		) last ORDER BY id`, runID, afterID, limit)
	return all(rows, err, func(r pgx.CollectableRow) (l runs.LogLine, err error) {
		err = r.Scan(&l.ID, &l.RunID, &l.Line, &l.At)
		return l, err
	})
}
