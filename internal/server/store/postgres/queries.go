package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core/runs"
	"github.com/bitbyone/uniflow/internal/server/core/threads"
)

// threads.Store

const threadCols = `id, project_id, title, state, status_text, coalesce(lead, ''), flow, created_by, coalesce(from_thread_id, 0), branch, slack_channel, slack_thread_ts, slack_status_ts, created_at, updated_at`

func scanThread(r pgx.CollectableRow) (t threads.Thread, err error) {
	err = r.Scan(&t.ID, &t.ProjectID, &t.Title, &t.State, &t.StatusText, &t.Lead, &t.Flow, &t.CreatedBy, &t.FromThread, &t.Branch, &t.SlackChannel, &t.SlackThreadTS, &t.SlackStatusTS, &t.CreatedAt, &t.UpdatedAt)
	return t, err
}

func (s *Store) CreateThread(ctx context.Context, t *threads.Thread) error {
	return s.q(ctx).QueryRow(ctx, `
		INSERT INTO threads (project_id, title, state, status_text, lead, flow, created_by, slack_channel, slack_thread_ts, slack_status_ts, from_thread_id)
		VALUES ($1, $2, $3, $4, NULLIF($5::text, ''), $6, $7, $8, $9, $10, NULLIF($11::bigint, 0)) RETURNING id, created_at, updated_at`,
		t.ProjectID, t.Title, t.State, t.StatusText, t.Lead, t.Flow, t.CreatedBy, t.SlackChannel, t.SlackThreadTS, t.SlackStatusTS, t.FromThread,
	).Scan(&t.ID, &t.CreatedAt, &t.UpdatedAt)
}

func (s *Store) GetThread(ctx context.Context, id int64) (threads.Thread, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+threadCols+` FROM threads WHERE id = $1`, id)
	return one(rows, err, scanThread, "thread", id)
}

func (s *Store) LockThread(ctx context.Context, id int64) (threads.Thread, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+threadCols+` FROM threads WHERE id = $1 FOR UPDATE`, id)
	return one(rows, err, scanThread, "thread", id)
}

func (s *Store) UpdateThread(ctx context.Context, t threads.Thread) error {
	tag, err := s.q(ctx).Exec(ctx, `
		UPDATE threads SET title = $2, state = $3, status_text = $4, slack_channel = $5, slack_thread_ts = $6,
			slack_status_ts = $7, lead = NULLIF($8::text, ''), flow = $9, updated_at = now() WHERE id = $1`,
		t.ID, t.Title, t.State, t.StatusText, t.SlackChannel, t.SlackThreadTS, t.SlackStatusTS, t.Lead, t.Flow)
	return affected(tag, err, "thread", t.ID)
}

func (s *Store) ListThreads(ctx context.Context, f threads.Filter) ([]threads.Thread, error) {
	limit := f.Limit
	if limit <= 0 {
		limit = 1000
	}
	rows, err := s.q(ctx).Query(ctx, `SELECT `+threadCols+` FROM threads WHERE $1 = 0 OR project_id = $1 ORDER BY id DESC LIMIT $2`, f.ProjectID, limit)
	return all(rows, err, scanThread)
}

func (s *Store) ThreadBySlack(ctx context.Context, channel, threadTS string) (threads.Thread, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+threadCols+` FROM threads WHERE slack_channel = $1 AND slack_thread_ts = $2 AND $2 <> ''`, channel, threadTS)
	return one(rows, err, scanThread, "Slack thread", channel+"/"+threadTS)
}

// A message comes with what its attachments are, without their data.
const messageCols = `id, thread_id, author, text, question_id, coalesce(to_persona, ''), kind, slack_ts, created_at,
	(SELECT json_agg(json_build_object('id', a.id, 'thread_id', a.thread_id, 'name', a.name, 'mime', a.mime, 'size', octet_length(a.data)) ORDER BY a.id)
		FROM attachments a WHERE a.message_id = messages.id)`

func scanMessage(r pgx.CollectableRow) (m threads.Message, err error) {
	err = r.Scan(&m.ID, &m.ThreadID, &m.Author, &m.Text, &m.QuestionID, &m.To, &m.Kind, &m.SlackTS, &m.CreatedAt, &m.Attachments)
	return m, err
}

func (s *Store) CreateMessage(ctx context.Context, m *threads.Message) error {
	return s.q(ctx).QueryRow(ctx, `
		INSERT INTO messages (thread_id, author, text, question_id, to_persona, kind, slack_ts)
		VALUES ($1, $2, $3, $4, NULLIF($5::text, ''), $6, $7)
		RETURNING id, created_at`, m.ThreadID, m.Author, m.Text, m.QuestionID, m.To, m.Kind, m.SlackTS).Scan(&m.ID, &m.CreatedAt)
}

func (s *Store) GetMessage(ctx context.Context, id int64) (threads.Message, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+messageCols+` FROM messages WHERE id = $1`, id)
	return one(rows, err, scanMessage, "message", id)
}

func (s *Store) MessageBySlack(ctx context.Context, channel, ts string) (threads.Message, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+messageCols+` FROM messages
		WHERE slack_ts = $2 AND $2 <> '' AND thread_id IN (SELECT id FROM threads WHERE slack_channel = $1) ORDER BY id LIMIT 1`, channel, ts)
	return one(rows, err, scanMessage, "Slack message", channel+"/"+ts)
}

func (s *Store) UpdateMessage(ctx context.Context, m threads.Message) error {
	tag, err := s.q(ctx).Exec(ctx, `UPDATE messages SET text = $2, slack_ts = $3 WHERE id = $1`, m.ID, m.Text, m.SlackTS)
	return affected(tag, err, "message", m.ID)
}

func (s *Store) ListMessages(ctx context.Context, threadID, afterID int64) ([]threads.Message, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+messageCols+` FROM messages WHERE thread_id = $1 AND id > $2 ORDER BY id`, threadID, afterID)
	return all(rows, err, scanMessage)
}

func (s *Store) GetFlowRun(ctx context.Context, threadID int64) (threads.FlowRun, bool, error) {
	var f threads.FlowRun
	var state []byte
	err := s.q(ctx).QueryRow(ctx, `SELECT name, source, state, updated_at FROM thread_flows WHERE thread_id = $1`, threadID).
		Scan(&f.Name, &f.Source, &state, &f.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return f, false, nil
	}
	if err != nil {
		return f, false, err
	}
	if err := json.Unmarshal(state, &f); err != nil {
		return f, false, err
	}
	f.ThreadID = threadID
	return f, true, nil
}

// PutFlowRun keeps a flow run's state as JSON beside its name and source.
func (s *Store) PutFlowRun(ctx context.Context, f threads.FlowRun) error {
	state, err := json.Marshal(f)
	if err != nil {
		return err
	}
	_, err = s.q(ctx).Exec(ctx, `
		INSERT INTO thread_flows (thread_id, name, source, state, updated_at) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (thread_id) DO UPDATE SET name = $2, source = $3, state = $4, updated_at = $5`,
		f.ThreadID, f.Name, f.Source, state, f.UpdatedAt)
	return err
}

const eventCols = `id, thread_id, coalesce(run_id, 0), at, kind, actor, actor_kind, target, summary, data`

func scanEvent(r pgx.CollectableRow) (e threads.Event, err error) {
	var data []byte
	err = r.Scan(&e.ID, &e.ThreadID, &e.RunID, &e.At, &e.Kind, &e.Actor, &e.ActorKind, &e.Target, &e.Summary, &data)
	if len(data) > 0 {
		e.Data = data
	}
	return e, err
}

func (s *Store) CreateEvent(ctx context.Context, e *threads.Event) error {
	var data any
	if len(e.Data) > 0 {
		data = string(e.Data)
	}
	return s.q(ctx).QueryRow(ctx, `
		INSERT INTO thread_events (thread_id, run_id, at, kind, actor, actor_kind, target, summary, data)
		VALUES ($1, NULLIF($2::bigint, 0), $3, $4, $5, $6, $7, $8, $9::jsonb) RETURNING id`,
		e.ThreadID, e.RunID, e.At, e.Kind, e.Actor, e.ActorKind, e.Target, e.Summary, data).Scan(&e.ID)
}

func (s *Store) ListEvents(ctx context.Context, threadID, afterID int64) ([]threads.Event, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+eventCols+` FROM thread_events WHERE thread_id = $1 AND id > $2 ORDER BY id`, threadID, afterID)
	return all(rows, err, scanEvent)
}

const questionCols = `id, thread_id, coalesce(run_id, 0), call_id, text, options, answer, answered_by, answered_at, created_at`

func scanQuestion(r pgx.CollectableRow) (q threads.Question, err error) {
	err = r.Scan(&q.ID, &q.ThreadID, &q.RunID, &q.CallID, &q.Text, &q.Options, &q.Answer, &q.AnsweredBy, &q.AnsweredAt, &q.CreatedAt)
	return q, err
}

func (s *Store) CreateQuestion(ctx context.Context, q *threads.Question) error {
	opts := q.Options
	if opts == nil {
		opts = []threads.Option{}
	}
	return s.q(ctx).QueryRow(ctx, `
		INSERT INTO questions (thread_id, run_id, call_id, text, options) VALUES ($1, NULLIF($2::bigint, 0), $3, $4, $5)
		RETURNING id, created_at`, q.ThreadID, q.RunID, q.CallID, q.Text, opts).Scan(&q.ID, &q.CreatedAt)
}

func (s *Store) LockQuestion(ctx context.Context, id int64) (threads.Question, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+questionCols+` FROM questions WHERE id = $1 FOR UPDATE`, id)
	return one(rows, err, scanQuestion, "question", id)
}

func (s *Store) UpdateQuestion(ctx context.Context, q threads.Question) error {
	tag, err := s.q(ctx).Exec(ctx, `UPDATE questions SET answer = $2, answered_by = $3, answered_at = $4 WHERE id = $1`,
		q.ID, q.Answer, q.AnsweredBy, q.AnsweredAt)
	return affected(tag, err, "question", q.ID)
}

func (s *Store) ListQuestions(ctx context.Context, threadID int64) ([]threads.Question, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+questionCols+` FROM questions WHERE thread_id = $1 ORDER BY id`, threadID)
	return all(rows, err, scanQuestion)
}

func (s *Store) OpenQuestions(ctx context.Context) ([]threads.Question, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT `+questionCols+` FROM questions
		WHERE answered_at IS NULL AND thread_id IN (SELECT id FROM threads WHERE state IN ('QUEUED', 'RUNNING', 'WAITING_HUMAN')) ORDER BY id`)
	return all(rows, err, scanQuestion)
}

func (s *Store) CreateAttachment(ctx context.Context, messageID int64, a *threads.Attachment) error {
	return s.q(ctx).QueryRow(ctx, `INSERT INTO attachments (thread_id, message_id, name, mime, data) VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		a.ThreadID, messageID, a.Name, a.MIME, a.Data).Scan(&a.ID)
}

func (s *Store) GetAttachment(ctx context.Context, id int64) (threads.Attachment, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT id, thread_id, name, mime, data FROM attachments WHERE id = $1`, id)
	return one(rows, err, func(r pgx.CollectableRow) (a threads.Attachment, err error) {
		err = r.Scan(&a.ID, &a.ThreadID, &a.Name, &a.MIME, &a.Data)
		a.Size = len(a.Data)
		return a, err
	}, "attachment", id)
}

// runs.Store

const runCols = `id, thread_id, persona, state, coalesce(worker_id, ''), agent, model, effort, env, token, read_cursor, summary, error,
	attach_command, usage, given_tokens, steps, created_at, assigned_at, started_at, finished_at`

func scanRun(r pgx.CollectableRow) (x runs.Run, err error) {
	err = r.Scan(&x.ID, &x.ThreadID, &x.Persona, &x.State, &x.WorkerID, &x.Agent, &x.Model, &x.Effort, &x.Env, &x.Token,
		&x.ReadCursor, &x.Summary, &x.Error, &x.AttachCommand, &x.Usage, &x.GivenTokens, &x.Steps, &x.CreatedAt, &x.AssignedAt, &x.StartedAt, &x.FinishedAt)
	return x, err
}

func (s *Store) CreateRun(ctx context.Context, r *runs.Run) error {
	return s.q(ctx).QueryRow(ctx, `
		INSERT INTO runs (thread_id, persona, state, agent, model, effort, env) VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at`, r.ThreadID, r.Persona, r.State, r.Agent, r.Model, r.Effort, r.Env).Scan(&r.ID, &r.CreatedAt)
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
		UPDATE runs SET state = $2, worker_id = NULLIF($3::text, ''), agent = $4, model = $5, effort = $6, env = $7, token = $8,
			read_cursor = $9, summary = $10, error = $11, attach_command = $12, assigned_at = $13, started_at = $14,
			finished_at = $15, given_tokens = $16 WHERE id = $1`,
		r.ID, r.State, r.WorkerID, r.Agent, r.Model, r.Effort, r.Env, r.Token, r.ReadCursor, r.Summary, r.Error,
		r.AttachCommand, r.AssignedAt, r.StartedAt, r.FinishedAt, r.GivenTokens)
	return affected(tag, err, "run", r.ID)
}

func (s *Store) SetRunUsage(ctx context.Context, runID int64, u protocol.Usage) error {
	tag, err := s.q(ctx).Exec(ctx, `UPDATE runs SET usage = $2 WHERE id = $1`, runID, u)
	return affected(tag, err, "run", runID)
}

func (s *Store) SetRunSteps(ctx context.Context, runID int64, steps []runs.Step) error {
	tag, err := s.q(ctx).Exec(ctx, `UPDATE runs SET steps = $2 WHERE id = $1`, runID, steps)
	return affected(tag, err, "run", runID)
}

func (s *Store) StartedRuns(ctx context.Context, env string, limit int) ([]runs.Run, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+runCols+` FROM runs WHERE env = $1 AND steps <> '[]' ORDER BY id DESC LIMIT $2`, env, limit)
	return all(rows, err, scanRun)
}

func (s *Store) EndedRuns(ctx context.Context, limit int) ([]runs.Run, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+runCols+` FROM runs WHERE finished_at IS NOT NULL ORDER BY finished_at DESC LIMIT $1`, limit)
	return all(rows, err, scanRun)
}

func (s *Store) ListRuns(ctx context.Context, threadID int64) ([]runs.Run, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+runCols+` FROM runs WHERE thread_id = $1 ORDER BY id`, threadID)
	return all(rows, err, scanRun)
}

func (s *Store) LastMeasured(ctx context.Context, agent, model string) (runs.Run, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT `+runCols+` FROM runs
		WHERE agent = $1 AND model = $2 AND given_tokens > 0 AND (usage->>'context_start')::bigint > 0
		ORDER BY id DESC LIMIT 1`, agent, model)
	return one(rows, err, scanRun, "a measured run of", agent)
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
