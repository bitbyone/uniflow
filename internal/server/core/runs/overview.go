package runs

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/bitbyone/uniflow/internal/server/core/threads"
)

// Overview is how a project's work goes: its threads by state, and what its
// runs used, all told, over the last week and by persona.
type Overview struct {
	ProjectID  int64                 `json:"project_id"`
	Threads    map[threads.State]int `json:"threads"`
	Runs       int                   `json:"runs"`
	ActiveRuns int                   `json:"active_runs"`
	Total      Spent                 `json:"total"`
	Week       Spent                 `json:"week"`
	ByPersona  []PersonaSpent        `json:"by_persona"`
	// LastActivity is when a thread of the project last changed.
	LastActivity *time.Time `json:"last_activity"`
	// Latest is that thread.
	Latest *threads.Thread `json:"latest"`
	// Now is what is going on, what waits for a person first.
	Now []Doing `json:"now"`
	// Days are the threads opened each day of the last overviewDays, today
	// the last.
	Days []Day `json:"days"`
}

// Doing is a persona at work on a thread, or its question a person has yet
// to answer.
type Doing struct {
	ThreadID int64     `json:"thread_id"`
	Persona  string    `json:"persona"`
	Question bool      `json:"question"`
	Text     string    `json:"text"`
	Since    time.Time `json:"since"`
}

type Day struct {
	Date    string `json:"date"`
	Threads int    `json:"threads"`
}

// Spent is what runs used: tokens in and out, and cost where the agents
// say it.
type Spent struct {
	Threads      int     `json:"threads"`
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

// overviewThreads is how many of a project's latest threads an overview reads.
const overviewThreads = 1000

const overviewDays = 14

// ProjectOverview sums up a project's threads and runs.
func (s *Service) ProjectOverview(ctx context.Context, projectID int64) (Overview, error) {
	o := Overview{ProjectID: projectID, Threads: map[threads.State]int{}, ByPersona: []PersonaSpent{}, Now: []Doing{}}
	ts, err := s.Threads.List(ctx, threads.Filter{ProjectID: projectID, Limit: overviewThreads})
	if err != nil {
		return o, err
	}
	weekAgo := s.now().Add(-7 * 24 * time.Hour)
	byPersona := map[string]*PersonaSpent{}
	o.Days = byDay(ts, s.now())
	for _, t := range ts {
		o.Threads[t.State]++
		o.Total.Threads++
		if t.CreatedAt.After(weekAgo) {
			o.Week.Threads++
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

// byDay counts the threads opened each of the last days, in the server's
// own time.
func byDay(ts []threads.Thread, now time.Time) []Day {
	days := make([]Day, overviewDays)
	at := map[string]*Day{}
	for i := range days {
		days[i].Date = now.AddDate(0, 0, i-overviewDays+1).Format(time.DateOnly)
		at[days[i].Date] = &days[i]
	}
	for _, t := range ts {
		if d := at[t.CreatedAt.In(now.Location()).Format(time.DateOnly)]; d != nil {
			d.Threads++
		}
	}
	return days
}

// doing is what goes on in a thread: its open questions, or else its runs.
func (s *Service) doing(ctx context.Context, t threads.Thread, rs []Run) ([]Doing, error) {
	var out []Doing
	if t.State == threads.StateWaitingHuman {
		qs, err := s.Threads.Questions(ctx, t.ID)
		if err != nil {
			return nil, err
		}
		for _, q := range qs {
			if !q.Open() {
				continue
			}
			d := Doing{ThreadID: t.ID, Persona: t.Lead, Question: true, Text: q.Text, Since: q.CreatedAt}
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
			out = append(out, Doing{ThreadID: t.ID, Persona: r.Persona, Text: cmp.Or(t.StatusText, t.Title), Since: r.CreatedAt})
		}
	}
	return out, nil
}
