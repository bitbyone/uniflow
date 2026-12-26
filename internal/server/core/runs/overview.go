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
	// Latest is that task.
	Latest *tasks.Task `json:"latest"`
	// Now is what is going on, what waits for a person first.
	Now []Doing `json:"now"`
	// Days are the tasks opened each day of the last overviewDays, today
	// the last.
	Days []Day `json:"days"`
}

// Doing is a persona at work on a task, or its question a person has yet
// to answer.
type Doing struct {
	TaskID   int64     `json:"task_id"`
	Persona  string    `json:"persona"`
	Question bool      `json:"question"`
	Text     string    `json:"text"`
	Since    time.Time `json:"since"`
}

type Day struct {
	Date  string `json:"date"`
	Tasks int    `json:"tasks"`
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

const overviewDays = 14

// ProjectOverview sums up a project's tasks and runs.
func (s *Service) ProjectOverview(ctx context.Context, projectID int64) (Overview, error) {
	o := Overview{ProjectID: projectID, Tasks: map[tasks.State]int{}, ByPersona: []PersonaSpent{}, Now: []Doing{}}
	ts, err := s.Tasks.List(ctx, tasks.Filter{ProjectID: projectID, Limit: overviewTasks})
	if err != nil {
		return o, err
	}
	weekAgo := s.now().Add(-7 * 24 * time.Hour)
	byPersona := map[string]*PersonaSpent{}
	o.Days = byDay(ts, s.now())
	for _, t := range ts {
		o.Tasks[t.State]++
		o.Total.Tasks++
		if t.CreatedAt.After(weekAgo) {
			o.Week.Tasks++
		}
		if o.LastActivity == nil || t.UpdatedAt.After(*o.LastActivity) {
			at := t.UpdatedAt
			o.LastActivity, o.Latest = &at, &t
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
		doing, err := s.doing(ctx, t, rs)
		if err != nil {
			return o, err
		}
		o.Now = append(o.Now, doing...)
	}
	for _, p := range byPersona {
		o.ByPersona = append(o.ByPersona, *p)
	}
	slices.SortFunc(o.ByPersona, func(a, b PersonaSpent) int {
		return cmp.Or(cmp.Compare(b.Cost, a.Cost), cmp.Compare(b.Runs, a.Runs), cmp.Compare(a.Persona, b.Persona))
	})
	slices.SortStableFunc(o.Now, func(a, b Doing) int {
		if a.Question != b.Question {
			if a.Question {
				return -1
			}
			return 1
		}
		return b.Since.Compare(a.Since)
	})
	return o, nil
}

// byDay counts the tasks opened each of the last days, in the server's
// own time.
func byDay(ts []tasks.Task, now time.Time) []Day {
	days := make([]Day, overviewDays)
	at := map[string]*Day{}
	for i := range days {
		days[i].Date = now.AddDate(0, 0, i-overviewDays+1).Format(time.DateOnly)
		at[days[i].Date] = &days[i]
	}
	for _, t := range ts {
		if d := at[t.CreatedAt.In(now.Location()).Format(time.DateOnly)]; d != nil {
			d.Tasks++
		}
	}
	return days
}

// doing is what goes on in a task: its open questions, or else its runs.
func (s *Service) doing(ctx context.Context, t tasks.Task, rs []Run) ([]Doing, error) {
	var out []Doing
	if t.State == tasks.StateWaitingHuman {
		qs, err := s.Tasks.Questions(ctx, t.ID)
		if err != nil {
			return nil, err
		}
		for _, q := range qs {
			if !q.Open() {
				continue
			}
			d := Doing{TaskID: t.ID, Persona: t.Lead, Question: true, Text: q.Text, Since: q.CreatedAt}
			for _, r := range rs {
				if r.ID == q.RunID {
					d.Persona = r.Persona
				}
			}
			out = append(out, d)
		}
		return out, nil
	}
	for _, r := range rs {
		if r.State.Active() {
			out = append(out, Doing{TaskID: t.ID, Persona: r.Persona, Text: cmp.Or(t.StatusText, t.Title), Since: r.CreatedAt})
		}
	}
	return out, nil
}
