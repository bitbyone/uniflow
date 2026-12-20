package runs

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/bitbyone/uniflow/internal/server/core/tasks"
)

// Overview is how a project's work goes: its tasks by state, and what its
// runs used, all told, over the last week and by persona.
type Overview struct {
	ProjectID  int64               `json:"project_id"`
	Tasks      map[tasks.State]int `json:"tasks"`
	Runs       int                 `json:"runs"`
	ActiveRuns int                 `json:"active_runs"`
	Total      Spent               `json:"total"`
	Week       Spent               `json:"week"`
	ByPersona  []PersonaSpent      `json:"by_persona"`
	// LastActivity is when a task of the project last changed.
	LastActivity *time.Time `json:"last_activity"`
}

// Spent is what runs used: tokens in and out, and cost where the agents
// say it.
type Spent struct {
	Tasks        int     `json:"tasks"`
	Runs         int     `json:"runs"`
	InputTokens  int64   `json:"input_tokens"`
	OutputTokens int64   `json:"output_tokens"`
	CachedTokens int64   `json:"cached_tokens"`
	Cost         float64 `json:"cost"`
	Currency     string  `json:"currency"`
}

type PersonaSpent struct {
	Persona string `json:"persona"`
	Spent
}

func (s *Spent) add(r Run) {
	s.Runs++
	s.InputTokens += r.Usage.InputTokens
	s.OutputTokens += r.Usage.OutputTokens
	s.CachedTokens += r.Usage.CachedReadTokens + r.Usage.CachedWriteTokens
	s.Cost += r.Usage.Cost
	s.Currency = cmp.Or(s.Currency, r.Usage.Currency)
}

// overviewTasks is how many of a project's latest tasks an overview reads.
const overviewTasks = 1000

// ProjectOverview sums up a project's tasks and runs.
func (s *Service) ProjectOverview(ctx context.Context, projectID int64) (Overview, error) {
	o := Overview{ProjectID: projectID, Tasks: map[tasks.State]int{}, ByPersona: []PersonaSpent{}}
	ts, err := s.Tasks.List(ctx, tasks.Filter{ProjectID: projectID, Limit: overviewTasks})
	if err != nil {
		return o, err
	}
	weekAgo := s.now().Add(-7 * 24 * time.Hour)
	byPersona := map[string]*PersonaSpent{}
	for _, t := range ts {
		o.Tasks[t.State]++
		o.Total.Tasks++
		if t.CreatedAt.After(weekAgo) {
			o.Week.Tasks++
		}
		if o.LastActivity == nil || t.UpdatedAt.After(*o.LastActivity) {
			at := t.UpdatedAt
			o.LastActivity = &at
		}
		rs, err := s.Store.ListRuns(ctx, t.ID)
		if err != nil {
			return o, err
		}
		for _, r := range rs {
			o.Runs++
			if r.State.Active() {
				o.ActiveRuns++
			}
			o.Total.add(r)
			if r.CreatedAt.After(weekAgo) {
				o.Week.add(r)
			}
			p := byPersona[r.Persona]
			if p == nil {
				p = &PersonaSpent{Persona: r.Persona}
				byPersona[r.Persona] = p
			}
			p.add(r)
		}
	}
	for _, p := range byPersona {
		o.ByPersona = append(o.ByPersona, *p)
	}
	slices.SortFunc(o.ByPersona, func(a, b PersonaSpent) int {
		return cmp.Or(cmp.Compare(b.Cost, a.Cost), cmp.Compare(b.Runs, a.Runs), cmp.Compare(a.Persona, b.Persona))
	})
	return o, nil
}
