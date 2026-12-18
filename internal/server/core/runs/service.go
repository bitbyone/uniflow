package runs

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"time"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/fleet"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/core/tasks"
)

// startGrace is how long a worker may take to report a run it was given
// before the run counts as lost.
const startGrace = 30 * time.Second

type Deps struct {
	Store    Store
	Tx       core.TxRunner
	Pub      core.Publisher
	Gateway  Gateway
	Renderer Renderer
	Tasks    *tasks.Service
	Projects *projects.Service
	Config   *config.Service
	Fleet    *fleet.Service
	Log      *slog.Logger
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

func (s *Service) List(ctx context.Context, taskID int64) ([]Run, error) {
	return s.Store.ListRuns(ctx, taskID)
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

// tasks.Hooks.

func (s *Service) TaskOpened(ctx context.Context, t tasks.Task) error {
	if _, ok, err := s.activeRun(ctx, t.ID); err != nil || ok {
		return err
	}
	p, err := s.Projects.Get(ctx, t.ProjectID)
	if err != nil {
		return fmt.Errorf("project of task %d: %w", t.ID, err)
	}
	persona, err := s.Config.Persona(ctx, p.Persona)
	if err != nil {
		return fmt.Errorf("persona %s of project %s: %w", p.Persona, p.Name, err)
	}
	r := Run{TaskID: t.ID, Persona: persona.Name, State: StateQueued, Agent: persona.Agent,
		Model: persona.Model, Effort: persona.Effort, Env: p.Env}
	if err := s.Store.CreateRun(ctx, &r); err != nil {
		return err
	}
	out := core.OutboxFrom(ctx)
	out.Publish(core.LiveEvent{Kind: core.LiveRunUpdated, TaskID: t.ID, ID: r.ID})
	out.After(s.Kick)
	return nil
}

func (s *Service) HumanMessage(ctx context.Context, t tasks.Task, m tasks.Message) error {
	r, ok, err := s.activeRun(ctx, t.ID)
	if err != nil {
		return err
	}
	if !ok {
		return s.TaskOpened(ctx, t)
	}
	if r.State != StateRunning {
		return nil // the prompt of a run yet to start holds the whole thread
	}
	unread, err := s.unread(ctx, r)
	if err != nil {
		return err
	}
	d := protocol.DeliverMessage{RunID: r.ID, Unread: len(unread), From: m.Author.DisplayName}
	s.after(ctx, "deliver", r, func(ctx context.Context) error { return s.Gateway.Deliver(ctx, r.WorkerID, d) })
	return nil
}

func (s *Service) QuestionAnswered(ctx context.Context, q tasks.Question) error {
	r, err := s.Store.GetRun(ctx, q.RunID)
	if err != nil || !r.State.OnWorker() || q.CallID == "" {
		return err
	}
	res := protocol.ToolResult{CallID: q.CallID, Text: "The person answered: " + q.Answer}
	s.after(ctx, "tool result", r, func(ctx context.Context) error { return s.Gateway.ToolResult(ctx, r.WorkerID, res) })
	return nil
}

func (s *Service) TaskClosed(ctx context.Context, t tasks.Task) error {
	r, ok, err := s.activeRun(ctx, t.ID)
	if err != nil || !ok {
		return err
	}
	return s.end(ctx, r, StateStopped, "", "closed by the person")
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
	if onWorker {
		stop := protocol.StopRun{RunID: r.ID, Reason: why}
		s.after(ctx, "stop", r, func(ctx context.Context) error { return s.Gateway.StopRun(ctx, r.WorkerID, stop) })
	}
	s.after(ctx, "kick", r, func(context.Context) error { s.Kick(); return nil })
	return nil
}

// Helpers.

func (s *Service) activeRun(ctx context.Context, taskID int64) (Run, bool, error) {
	rs, err := s.Store.ListRuns(ctx, taskID)
	if err != nil {
		return Run{}, false, err
	}
	for _, r := range rs {
		if r.State.Active() {
			return r, true, nil
		}
	}
	return Run{}, false, nil
}

func (s *Service) update(ctx context.Context, r Run) error {
	if err := s.Store.UpdateRun(ctx, r); err != nil {
		return err
	}
	core.OutboxFrom(ctx).Publish(core.LiveEvent{Kind: core.LiveRunUpdated, TaskID: r.TaskID, ID: r.ID})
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

// unread lists the person's messages the run has not read, answers to its
// questions aside: those reached it as tool results.
func (s *Service) unread(ctx context.Context, r Run) ([]tasks.Message, error) {
	ms, err := s.Tasks.Messages(ctx, r.TaskID, r.ReadCursor)
	if err != nil {
		return nil, err
	}
	var out []tasks.Message
	for _, m := range ms {
		if m.Author.Kind == tasks.AuthorHuman && m.QuestionID == nil {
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
