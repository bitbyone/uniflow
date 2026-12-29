package runs

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/blocks"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/fleet"
	"github.com/bitbyone/uniflow/internal/server/core/knowledge"
	"github.com/bitbyone/uniflow/internal/server/core/mcps"
	"github.com/bitbyone/uniflow/internal/server/core/plans"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/core/threads"
)

// startGrace is how long a worker may take to report a run it was given
// before the run counts as lost.
const startGrace = 30 * time.Second

type Deps struct {
	Store     Store
	Tx        core.TxRunner
	Pub       core.Publisher
	Gateway   Gateway
	Renderer  Renderer
	Threads   *threads.Service
	Projects  *projects.Service
	Config    *config.Service
	Fleet     *fleet.Service
	Plans     *plans.Service
	Knowledge *knowledge.Service
	Blocks    *blocks.Service
	MCPs      *mcps.Service
	Log       *slog.Logger
}

type Service struct {
	Deps
	kick chan struct{}
	now  func() time.Time
}

func NewService(d Deps) *Service {
	if d.Log == nil {
		d.Log = slog.Default()
	}
	return &Service{Deps: d, kick: make(chan struct{}, 1), now: time.Now}
}

func (s *Service) commit(ctx context.Context, fn func(ctx context.Context) error) error {
	return core.Commit(ctx, s.Tx, s.Pub, fn)
}

func (s *Service) Get(ctx context.Context, id int64) (Run, error) { return s.Store.GetRun(ctx, id) }

func (s *Service) List(ctx context.Context, threadID int64) ([]Run, error) {
	return s.Store.ListRuns(ctx, threadID)
}

func (s *Service) Logs(ctx context.Context, runID, afterID int64, limit int) ([]LogLine, error) {
	return s.Store.ListLogs(ctx, runID, afterID, limit)
}

// Kick asks the dispatcher to look at the queue now.
func (s *Service) Kick() {
	select {
	case s.kick <- struct{}{}:
	default:
	}
}

// Run dispatches queued runs whenever kicked, and every few seconds in
// case a kick was missed, until ctx ends.
func (s *Service) Run(ctx context.Context) {
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	for {
		for {
			ok, err := s.DispatchOne(ctx)
			if err != nil {
				s.Log.Error("dispatch", "err", err)
			}
			if !ok {
				break
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-s.kick:
		case <-t.C:
		}
	}
}

// threads.Hooks.

// ThreadOpened puts the thread's lead to work: the persona it names, or the
// project's lead, which it then names.
func (s *Service) ThreadOpened(ctx context.Context, t threads.Thread) error {
	p, err := s.Projects.Get(ctx, t.ProjectID)
	if err != nil {
		return fmt.Errorf("project of thread %d: %w", t.ID, err)
	}
	if t.Flow, err = s.pickFlow(ctx, t, p); err != nil {
		return err
	}
	if t.Flow != Free {
		return s.startFlow(ctx, t, p)
	}
	if t.Lead == "" {
		t.Lead = p.Persona
		if err := s.Threads.SetLead(ctx, t.ID, t.Lead); err != nil {
			return err
		}
	}
	if _, ok, err := s.activeRunOf(ctx, t.ID, t.Lead); err != nil || ok {
		return err
	}
	if _, err := s.Config.Persona(ctx, t.Lead); err != nil {
		return fmt.Errorf("persona %s of project %s: %w", t.Lead, p.Name, err)
	}
	_, err = s.queue(ctx, t.ID, p.Env, t.Lead, "", "")
	return err
}

// HumanMessage gets the person's message to the persona it names, else
// to the lead.
func (s *Service) HumanMessage(ctx context.Context, t threads.Thread, m threads.Message) error {
	tm, err := s.team(ctx, t.ID)
	if err != nil {
		return err
	}
	if tm.flow != nil && tm.flow.step.Kind() == "ask" {
		return nil // the flow waits for the person's answer, which Post took
	}
	if tm.flow != nil {
		return s.reach(ctx, tm, cmp.Or(m.To, tm.lead), m.Author.DisplayName)
	}
	if _, ok, err := s.activeRunOf(ctx, t.ID, tm.lead); err != nil {
		return err
	} else if !ok {
		// The lead is at work while anyone is: it ends the thread.
		if err := s.ThreadOpened(ctx, tm.thread); err != nil {
			return err
		}
	}
	return s.reach(ctx, tm, cmp.Or(m.To, tm.lead), m.Author.DisplayName)
}

func (s *Service) QuestionAnswered(ctx context.Context, q threads.Question, m threads.Message) error {
	if q.RunID == 0 && strings.HasPrefix(q.CallID, "flow") {
		return s.flowAnswered(ctx, q)
	}
	r, err := s.Store.GetRun(ctx, q.RunID)
	if err != nil || q.CallID == "" {
		return err
	}
	if p, err := s.Plans.ByQuestion(ctx, q.ID); err == nil {
		s.planAnswered(ctx, q, p, r)
		return nil
	}
	if !r.State.OnWorker() {
		return nil
	}
	res := protocol.ToolResult{CallID: q.CallID, Text: "The person answered: " + q.Answer + attached(m)}
	s.after(ctx, "tool result", r, func(ctx context.Context) error { return s.Gateway.ToolResult(ctx, r.WorkerID, res) })
	return nil
}

func (s *Service) ThreadClosed(ctx context.Context, t threads.Thread) error {
	if fr, ok, err := s.Threads.FlowRun(ctx, t.ID); err != nil {
		return err
	} else if ok && fr.Active() {
		fr.Step, fr.Ended = "", "closed"
		if err := s.Threads.SaveFlowRun(ctx, fr); err != nil {
			return err
		}
	}
	active, err := s.activeRuns(ctx, t.ID)
	if err != nil {
		return err
	}
	for _, r := range active {
		if err := s.end(ctx, r, StateStopped, "", "closed by the person"); err != nil {
			return err
		}
	}
	return nil
}

// end finishes a run in a final state and has its worker stop it.
func (s *Service) end(ctx context.Context, r Run, state State, summary, why string) error {
	r, err := s.Store.LockRun(ctx, r.ID)
	if err != nil || !r.State.Active() {
		return err
	}
	onWorker := r.State.OnWorker()
	now := s.now()
	r.State, r.FinishedAt, r.Summary = state, &now, summary
	if state != StateFinished {
		r.Error = why
	}
	if err := s.update(ctx, r); err != nil {
		return err
	}
	if err := s.Threads.Record(ctx, threads.Event{ThreadID: r.ThreadID, RunID: r.ID, Kind: threads.EventRunEnded, Actor: r.Persona, ActorKind: threads.AuthorAgent,
		Summary: fmt.Sprintf("%s %s", r.Persona, state), Data: threads.EventData(map[string]any{"state": state, "error": r.Error, "summary": summary, "usage": r.Usage})}); err != nil {
		return err
	}
	if onWorker {
		stop := protocol.StopRun{RunID: r.ID, Reason: why}
		s.after(ctx, "stop", r, func(ctx context.Context) error { return s.Gateway.StopRun(ctx, r.WorkerID, stop) })
	}
	s.after(ctx, "kick", r, func(context.Context) error { s.Kick(); return nil })
	return nil
}

// Helpers.

func (s *Service) update(ctx context.Context, r Run) error {
	if err := s.Store.UpdateRun(ctx, r); err != nil {
		return err
	}
	core.OutboxFrom(ctx).Publish(core.LiveEvent{Kind: core.LiveRunUpdated, ThreadID: r.ThreadID, ID: r.ID})
	return nil
}

// after sends something to a worker once the transaction commits; a
// failure is logged, as the worker may be gone by then.
func (s *Service) after(txCtx context.Context, what string, r Run, f func(ctx context.Context) error) {
	core.OutboxFrom(txCtx).After(func() {
		// Not the transaction's context: it has ended.
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := f(ctx); err != nil {
			s.Log.Warn("send to worker", "what", what, "run", r.ID, "worker", r.WorkerID, "err", err)
		}
	})
}

// unread lists the messages for the run's persona it has not read: those
// addressed to it, and for the lead the person's to the thread. Answers to
// its questions reached it as tool results.
func (s *Service) unread(ctx context.Context, r Run) ([]threads.Message, error) {
	tm, err := s.team(ctx, r.ThreadID)
	if err != nil {
		return nil, err
	}
	ms, err := s.Threads.Messages(ctx, r.ThreadID, r.ReadCursor)
	if err != nil {
		return nil, err
	}
	var out []threads.Message
	for _, m := range ms {
		mine := m.Author.Kind == threads.AuthorAgent && m.Author.Name == r.Persona
		forMe := m.To == r.Persona || (m.To == "" && m.Author.Kind == threads.AuthorHuman && r.Persona == tm.lead)
		if m.QuestionID == nil && !mine && forMe {
			out = append(out, m)
		}
	}
	return out, nil
}

func newToken() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
