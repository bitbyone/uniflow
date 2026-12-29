package postgres

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"

	"github.com/bitbyone/uniflow/internal/server/core/plans"
)

// plans.Store

const planCols = `id, spec, summary, state, by_who, coalesce(thread_id, 0), coalesce(run_id, 0), coalesce(question_id, 0), results, decided_by, created_at, decided_at`

func scanPlan(r pgx.CollectableRow) (p plans.Plan, err error) {
	var spec, results []byte
	err = r.Scan(&p.ID, &spec, &p.Summary, &p.State, &p.By, &p.ThreadID, &p.RunID, &p.QuestionID, &results, &p.DecidedBy, &p.CreatedAt, &p.DecidedAt)
	if err == nil {
		err = json.Unmarshal(spec, &p.Spec)
	}
	if err == nil {
		err = json.Unmarshal(results, &p.Results)
	}
	return p, err
}

func (s *Store) CreatePlan(ctx context.Context, p *plans.Plan) error {
	spec, _ := json.Marshal(p.Spec)
	results, _ := json.Marshal(p.Results)
	return s.q(ctx).QueryRow(ctx, `
		INSERT INTO plans (spec, summary, state, by_who, thread_id, run_id, question_id, results)
		VALUES ($1, $2, $3, $4, NULLIF($5::bigint, 0), NULLIF($6::bigint, 0), NULLIF($7::bigint, 0), $8) RETURNING id, created_at`,
		spec, p.Summary, p.State, p.By, p.ThreadID, p.RunID, p.QuestionID, results).Scan(&p.ID, &p.CreatedAt)
}

func (s *Store) GetPlan(ctx context.Context, id int64) (plans.Plan, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+planCols+` FROM plans WHERE id = $1`, id)
	return one(rows, err, scanPlan, "plan", id)
}

func (s *Store) LockPlan(ctx context.Context, id int64) (plans.Plan, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+planCols+` FROM plans WHERE id = $1 FOR UPDATE`, id)
	return one(rows, err, scanPlan, "plan", id)
}

func (s *Store) UpdatePlan(ctx context.Context, p plans.Plan) error {
	results, _ := json.Marshal(p.Results)
	tag, err := s.q(ctx).Exec(ctx, `
		UPDATE plans SET state = $2, question_id = NULLIF($3::bigint, 0), results = $4, decided_by = $5, decided_at = $6 WHERE id = $1`,
		p.ID, p.State, p.QuestionID, results, p.DecidedBy, p.DecidedAt)
	return affected(tag, err, "plan", p.ID)
}

func (s *Store) ListPlans(ctx context.Context, limit int) ([]plans.Plan, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+planCols+` FROM plans ORDER BY id DESC LIMIT $1`, limit)
	return all(rows, err, scanPlan)
}

func (s *Store) PlanByQuestion(ctx context.Context, questionID int64) (plans.Plan, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+planCols+` FROM plans WHERE question_id = $1`, questionID)
	return one(rows, err, scanPlan, "plan of question", questionID)
}
