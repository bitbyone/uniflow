package runs

import (
	"context"
	"fmt"
	"slices"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/knowledge"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/core/tasks"
)

// What workers report, as the hub adapter passes it on.

// AuthenticateWorker checks a connecting worker's credential.
func (s *Service) AuthenticateWorker(ctx context.Context, id, secret string) (bool, error) {
	w, err := s.Fleet.Authenticate(ctx, id, secret)
	return w.Approved, err
}

// WorkerHello registers a worker that connected and settles the runs it
// had: those it no longer has are lost.
func (s *Service) WorkerHello(ctx context.Context, h protocol.Hello) error {
	if err := s.Fleet.Connected(ctx, h); err != nil {
		return err
	}
	defer s.Kick()
	return s.reconcile(ctx, h.WorkerID, h.RunningRuns)
}

func (s *Service) WorkerGone(ctx context.Context, workerID string) error {
	return s.Fleet.Disconnected(ctx, workerID)
}

func (s *Service) WorkerHeartbeat(ctx context.Context, workerID string, hb protocol.Heartbeat) error {
	if err := s.Fleet.Heartbeat(ctx, workerID, hb); err != nil {
		return err
	}
	return s.reconcile(ctx, workerID, hb.RunningRuns)
}

func (s *Service) reconcile(ctx context.Context, workerID string, running []int64) error {
	active, err := s.Store.ActiveRuns(ctx)
	if err != nil {
		return err
	}
	for _, r := range active {
		if r.WorkerID != workerID || !r.State.OnWorker() || slices.Contains(running, r.ID) {
			continue
		}
		if r.AssignedAt != nil && s.now().Sub(*r.AssignedAt) < startGrace {
			continue
		}
		if err := s.lose(ctx, r, "worker "+workerID+" no longer has the run"); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) RunStarted(ctx context.Context, workerID string, rs protocol.RunStarted) error {
	return s.commit(ctx, func(ctx context.Context) error {
		r, err := s.onWorker(ctx, workerID, rs.RunID)
		if err != nil {
			return err
		}
		now := s.now()
		r.State, r.StartedAt, r.AttachCommand = StateRunning, &now, rs.AttachCommand
		if err := s.update(ctx, r); err != nil {
			return err
		}
		if err := s.Tasks.Record(ctx, tasks.Event{TaskID: r.TaskID, RunID: r.ID, Kind: tasks.EventRunStarted, Actor: r.Persona, ActorKind: tasks.AuthorAgent,
			Summary: r.Persona + " started", Data: tasks.EventData(map[string]any{"worker": workerID, "attach": rs.AttachCommand})}); err != nil {
			return err
		}
		return s.Tasks.Started(ctx, r.TaskID)
	})
}

func (s *Service) RunLog(ctx context.Context, workerID string, l protocol.RunLog) error {
	r, err := s.Store.GetRun(ctx, l.RunID)
	if err != nil {
		return err
	}
	if r.WorkerID != workerID {
		return fmt.Errorf("run %d is not on worker %s: %w", r.ID, workerID, core.ErrConflict)
	}
	if err := s.Store.AppendLogs(ctx, r.ID, l.Lines); err != nil {
		return err
	}
	s.Pub.Publish(core.LiveEvent{Kind: core.LiveRunLog, TaskID: r.TaskID, ID: r.ID})
	return nil
}

// RunUsage keeps what a run used so far.
func (s *Service) RunUsage(ctx context.Context, workerID string, u protocol.RunUsage) error {
	r, err := s.Store.GetRun(ctx, u.RunID)
	if err != nil {
		return err
	}
	if r.WorkerID != workerID {
		return fmt.Errorf("run %d is not on worker %s: %w", r.ID, workerID, core.ErrConflict)
	}
	if err := s.Store.SetRunUsage(ctx, r.ID, u.Usage); err != nil {
		return err
	}
	// A turn ended: what it used is what the run's totals grew by.
	if was := r.Usage; u.Usage.Turns > was.Turns {
		in, out, cost := u.Usage.InputTokens-was.InputTokens, u.Usage.OutputTokens-was.OutputTokens, u.Usage.Cost-was.Cost
		if err := s.Tasks.Record(ctx, tasks.Event{TaskID: r.TaskID, RunID: r.ID, Kind: tasks.EventTurn, Actor: r.Persona, ActorKind: tasks.AuthorAgent,
			Summary: fmt.Sprintf("turn %d", u.Usage.Turns), Data: tasks.EventData(map[string]any{"turn": u.Usage.Turns, "input_tokens": in,
				"output_tokens": out, "cached_tokens": u.Usage.CachedReadTokens - was.CachedReadTokens, "cost": cost, "currency": u.Usage.Currency,
				"context_used": u.Usage.ContextUsed, "context_size": u.Usage.ContextSize})}); err != nil {
			return err
		}
	}
	s.Pub.Publish(core.LiveEvent{Kind: core.LiveRunUpdated, TaskID: r.TaskID, ID: r.ID})
	return nil
}

// RunFinished is the worker saying the run's session ended. A run the
// agent finished, or the person stopped, has ended already; any other
// ending fails the task.
func (s *Service) RunFinished(ctx context.Context, workerID string, f protocol.RunFinished) error {
	return s.commit(ctx, func(ctx context.Context) error {
		r, err := s.Store.LockRun(ctx, f.RunID)
		if err != nil || r.WorkerID != workerID || !r.State.Active() {
			return err
		}
		why := "The agent's session ended before it finished"
		if f.Error != "" {
			why += ": " + f.Error
		}
		return s.lose(ctx, r, why)
	})
}

// lose fails a run that ended unexpectedly. The lead's fails its task and
// stops the others; another persona's tells the lead.
func (s *Service) lose(ctx context.Context, r Run, why string) error {
	return s.commit(ctx, func(ctx context.Context) error {
		tm, err := s.team(ctx, r.TaskID)
		if err != nil {
			return err
		}
		if err := s.end(ctx, r, StateFailed, "", why); err != nil {
			return err
		}
		if r.Persona != tm.lead {
			return s.handBack(ctx, tm, r, tasks.System(), tasks.KindResult, fmt.Sprintf("%s's session ended before it finished: %s.", r.Persona, why))
		}
		active, err := s.activeRuns(ctx, r.TaskID)
		if err != nil {
			return err
		}
		for _, o := range active {
			if err := s.end(ctx, o, StateStopped, "", "the lead's session ended"); err != nil {
				return err
			}
		}
		if tm.flow != nil {
			fr := tm.flow.run
			fr.Step, fr.Ended = "", projects.FlowFail
			if err := s.Tasks.SaveFlowRun(ctx, fr); err != nil {
				return err
			}
		}
		return s.Tasks.Fail(ctx, r.TaskID, why+".")
	})
}

// Files are the files of a run given to a worker: its skills and
// documents.
func (s *Service) Files(ctx context.Context, workerID string, runID int64) ([]knowledge.File, error) {
	r, err := s.Store.GetRun(ctx, runID)
	if err != nil {
		return nil, err
	}
	if r.WorkerID != workerID || !r.State.OnWorker() {
		return nil, fmt.Errorf("run %d is not active on worker %s: %w", runID, workerID, core.ErrConflict)
	}
	return s.Knowledge.RunFiles(ctx, runID)
}

// onWorker locks a run that a worker reports on, checking it is that
// worker's.
func (s *Service) onWorker(ctx context.Context, workerID string, runID int64) (Run, error) {
	r, err := s.Store.LockRun(ctx, runID)
	if err != nil {
		return r, err
	}
	if r.WorkerID != workerID || !r.State.OnWorker() {
		return r, fmt.Errorf("run %d is not active on worker %s: %w", runID, workerID, core.ErrConflict)
	}
	return r, nil
}
