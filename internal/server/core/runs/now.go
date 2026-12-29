package runs

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core/fleet"
	"github.com/bitbyone/uniflow/internal/server/core/threads"
)

// Now is what goes on in every project and room: what the agents ask, who
// is at work or about to be, and what ended last.
type Now struct {
	Asks   []Ask    `json:"asks"`
	Agents []AtWork `json:"agents"`
	Ended  []Ended  `json:"ended"`
	// Slots are how many of each worker's are taken.
	Slots map[string]int `json:"slots"`
}

// In is the thread something goes on in.
type In struct {
	ThreadID  int64  `json:"thread_id"`
	Title     string `json:"title"`
	ProjectID int64  `json:"project_id"`
}

// Ask is a question a person has yet to answer.
type Ask struct {
	In
	Persona  string           `json:"persona"`
	Question threads.Question `json:"question"`
}

// AtWork is a run still to do something, but for one that waits for a
// person's answer.
type AtWork struct {
	In
	RunID    int64  `json:"run_id"`
	Persona  string `json:"persona"`
	State    State  `json:"state"`
	Agent    string `json:"agent"`
	Env      string `json:"env"`
	WorkerID string `json:"worker_id"`
	// Step is how far its start is, "" while it is not known.
	Step string `json:"step"`
	// Text is what the agent says it does, if it does.
	Text string `json:"text"`
	// Since is when what it does now began, and Usually until when it
	// ends in all but rare starts, where earlier ones say.
	Since   time.Time  `json:"since"`
	Usually *time.Time `json:"usually"`
	// Lost says its worker is out of reach, since Since where known.
	Lost bool `json:"lost"`
	// Waits is why a queued run does not start yet, nil when it is about to.
	Waits *Waits `json:"waits"`
}

// Waits is why a queued run does not start.
type Waits struct {
	For WaitsFor `json:"for"`
	// Workers it waits for.
	Workers []string `json:"workers"`
	// Askers are the personas that hold a slot there while they wait for a
	// person's answer.
	Askers []string `json:"askers"`
}

type WaitsFor string

const (
	ForSlot   WaitsFor = "slot"   // every worker that could take it is full
	ForWorker WaitsFor = "worker" // none that is online could; others are offline
	ForSetup  WaitsFor = "setup"  // no worker has its env and agent
)

// Ended is a run that is over, with what came of it.
type Ended struct {
	In
	RunID   int64     `json:"run_id"`
	Persona string    `json:"persona"`
	State   State     `json:"state"`
	Text    string    `json:"text"`
	At      time.Time `json:"at"`
}

// endedShown is how many ended runs Now has.
const endedShown = 8

// Now is what goes on now, everywhere.
func (s *Service) Now(ctx context.Context) (Now, error) {
	l := look{s: s, asks: map[int64]bool{}, slots: map[string]int{}, threads: map[int64]threads.Thread{}, usual: map[string]map[string]time.Duration{}}
	n := Now{Asks: []Ask{}, Agents: []AtWork{}, Ended: []Ended{}, Slots: l.slots}
	var err error
	if l.active, err = s.Store.ActiveRuns(ctx); err != nil {
		return n, err
	}
	for _, r := range l.active {
		if r.State.OnWorker() {
			l.slots[r.WorkerID]++
		}
	}
	if l.workers, err = s.Fleet.List(ctx); err != nil {
		return n, err
	}
	qs, err := s.Threads.OpenQuestions(ctx)
	if err != nil {
		return n, err
	}
	for _, q := range qs {
		a, err := l.ask(ctx, q)
		if err != nil {
			return n, err
		}
		n.Asks = append(n.Asks, a)
	}
	for _, r := range l.active {
		if l.asks[r.ID] {
			continue
		}
		a, err := l.atWork(ctx, r)
		if err != nil {
			return n, err
		}
		n.Agents = append(n.Agents, a)
	}
	ended, err := s.Store.EndedRuns(ctx, endedShown)
	if err != nil {
		return n, err
	}
	for _, r := range ended {
		e, err := l.ended(ctx, r)
		if err != nil {
			return n, err
		}
		n.Ended = append(n.Ended, e)
	}
	return n, nil
}

// look is one look at what goes on, with what was read for it.
type look struct {
	s       *Service
	active  []Run
	workers []fleet.Worker
	// asks are the runs that wait for a person's answer, slots how many of
	// each worker's are taken.
	asks    map[int64]bool
	slots   map[string]int
	threads map[int64]threads.Thread
	usual   map[string]map[string]time.Duration // by env and step
}

func (l *look) thread(ctx context.Context, id int64) (threads.Thread, In, error) {
	t, ok := l.threads[id]
	if !ok {
		var err error
		if t, err = l.s.Threads.Get(ctx, id); err != nil {
			return t, In{}, err
		}
		l.threads[id] = t
	}
	return t, In{ThreadID: t.ID, Title: t.Title, ProjectID: t.ProjectID}, nil
}

func (l *look) ask(ctx context.Context, q threads.Question) (Ask, error) {
	t, in, err := l.thread(ctx, q.ThreadID)
	a := Ask{In: in, Persona: t.Lead, Question: q}
	if err != nil || q.RunID == 0 {
		return a, err // a flow's question is no run's
	}
	r, err := l.s.Store.GetRun(ctx, q.RunID)
	a.Persona, l.asks[r.ID] = r.Persona, true
	return a, err
}

func (l *look) atWork(ctx context.Context, r Run) (AtWork, error) {
	a := AtWork{RunID: r.ID, Persona: r.Persona, State: r.State, Agent: r.Agent, Env: r.Env, WorkerID: r.WorkerID}
	t, in, err := l.thread(ctx, r.ThreadID)
	if err != nil {
		return a, err
	}
	a.In = in
	if _, ok := l.usual[r.Env]; !ok {
		if l.usual[r.Env], err = l.s.usual(ctx, r.Env); err != nil {
			return a, err
		}
	}
	a.phase(r, l.usual[r.Env])
	if r.State == StateQueued {
		a.Waits = l.waits(r)
	} else if i := slices.IndexFunc(l.workers, func(w fleet.Worker) bool { return w.ID == r.WorkerID }); i < 0 || !l.workers[i].Status.Online {
		a.Lost, a.Usually = true, nil
		if i >= 0 && !l.workers[i].Status.LastSeen.IsZero() {
			a.Since = l.workers[i].Status.LastSeen
		}
	}
	a.Text, err = l.s.says(ctx, t, r)
	return a, err
}

func (l *look) ended(ctx context.Context, r Run) (Ended, error) {
	_, in, err := l.thread(ctx, r.ThreadID)
	e := Ended{In: in, RunID: r.ID, Persona: r.Persona, State: r.State, Text: r.Summary, At: *r.FinishedAt}
	if r.State != StateFinished {
		e.Text = r.Error
	}
	return e, err
}

// phase says what the run does now, since when and until when it usually
// does.
func (a *AtWork) phase(r Run, usual map[string]time.Duration) {
	a.Since = r.CreatedAt
	if r.AssignedAt != nil {
		a.Since = *r.AssignedAt
	}
	if r.StartedAt != nil {
		a.Since = *r.StartedAt
	}
	if len(r.Steps) == 0 {
		return
	}
	last := r.Steps[len(r.Steps)-1]
	a.Step, a.Since = last.Name, last.At
	if d, ok := usual[last.Name]; ok && last.Name != protocol.StepWork {
		until := last.At.Add(d)
		a.Usually = &until
	}
}

// waits says why a queued run does not start: which workers could take it
// and what they lack now.
func (l *look) waits(r Run) *Waits {
	full, offline := []string{}, []string{}
	for _, w := range l.workers {
		switch {
		case !w.Approved:
		case !w.Status.Online:
			// What its machine has is known only once it was online.
			if len(w.Status.Machine.Envs) == 0 || w.Offers(r.Env, r.Agent) {
				offline = append(offline, w.ID)
			}
		case !w.Offers(r.Env, r.Agent):
		case l.slots[w.ID] < w.Settings.Slots:
			return nil
		default:
			full = append(full, w.ID)
		}
	}
	askers := []string{}
	for _, o := range l.active {
		if l.asks[o.ID] && slices.Contains(full, o.WorkerID) && !slices.Contains(askers, o.Persona) {
			askers = append(askers, o.Persona)
		}
	}
	switch {
	case len(full) > 0:
		return &Waits{For: ForSlot, Workers: full, Askers: askers}
	case len(offline) > 0:
		return &Waits{For: ForWorker, Workers: offline, Askers: askers}
	}
	return &Waits{For: ForSetup, Workers: []string{}, Askers: askers}
}

// says is the thread's status where it is this run's agent that said it:
// one that does not lead has its name before it (see ToolUpdateStatus).
func (s *Service) says(ctx context.Context, t threads.Thread, r Run) (string, error) {
	if t.StatusText == "" || r.State != StateRunning {
		return "", nil
	}
	tm, err := s.team(ctx, t.ID)
	if err != nil {
		return "", err
	}
	for _, name := range tm.project.Members() {
		p, err := s.Config.Persona(ctx, name)
		if err != nil {
			continue // it is gone since
		}
		if text, ok := strings.CutPrefix(t.StatusText, p.DisplayName+": "); ok && name != tm.lead {
			if name == r.Persona {
				return text, nil
			}
			return "", nil
		}
	}
	if r.Persona == tm.lead {
		return t.StatusText, nil
	}
	return "", nil
}
