package runs

import (
	"context"
	"fmt"
	"strings"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/tasks"
)

// DispatchOne assigns one queued run to a worker with a free slot and
// starts it there. It reports whether it assigned one.
func (s *Service) DispatchOne(ctx context.Context) (bool, error) {
	var start func()
	outer := ctx
	err := s.commit(ctx, func(ctx context.Context) error {
		queued, err := s.Store.LockQueuedRuns(ctx, 20)
		if err != nil || len(queued) == 0 {
			return err
		}
		workers, err := s.Fleet.Available(ctx)
		if err != nil || len(workers) == 0 {
			return err
		}
		active, err := s.Store.ActiveRuns(ctx)
		if err != nil {
			return err
		}
		used := map[string]int{}
		for _, r := range active {
			if r.State.OnWorker() {
				used[r.WorkerID]++
			}
		}
		for _, r := range queued {
			for _, w := range workers {
				if !w.Offers(r.Env, r.Agent) || used[w.ID] >= w.Settings.Slots {
					continue
				}
				spec, err := s.assign(ctx, &r, w.ID)
				if err != nil {
					return err
				}
				start = func() { s.start(outer, r, spec) }
				return nil
			}
		}
		return nil
	})
	if start != nil {
		start()
	}
	return start != nil, err
}

func (s *Service) assign(ctx context.Context, r *Run, workerID string) (protocol.RunSpec, error) {
	now := s.now()
	r.State, r.WorkerID, r.AssignedAt, r.Token = StateAssigned, workerID, &now, newToken()
	spec, cursor, err := s.spec(ctx, *r)
	if err != nil {
		return spec, fmt.Errorf("run %d: %w", r.ID, err)
	}
	// The prompt holds the thread so far; only what comes after is unread.
	r.ReadCursor = cursor
	branches := []string{}
	for _, repo := range spec.Repos {
		branches = append(branches, repo.Branch.Name)
	}
	if err := s.Tasks.Record(ctx, tasks.Event{TaskID: r.TaskID, RunID: r.ID, Kind: tasks.EventRunAssigned, Actor: r.Persona, ActorKind: tasks.AuthorAgent,
		// The job token is a credential: the prompt is kept without it.
		Summary: r.Persona + " given to " + workerID, Data: tasks.EventData(map[string]any{"worker": workerID,
			"prompt": strings.ReplaceAll(spec.Prompt, r.Token, "<job token>"), "branches": branches,
			"agent": r.Agent, "model": r.Model, "effort": r.Effort})}); err != nil {
		return spec, err
	}
	return spec, s.update(ctx, *r)
}

func (s *Service) start(ctx context.Context, r Run, spec protocol.RunSpec) {
	err := s.Gateway.StartRun(ctx, r.WorkerID, spec)
	if err == nil {
		return
	}
	s.Log.Warn("start run", "run", r.ID, "worker", r.WorkerID, "err", err)
	// Back to the queue: the worker never got it.
	err = s.commit(ctx, func(ctx context.Context) error {
		cur, err := s.Store.LockRun(ctx, r.ID)
		if err != nil || cur.State != StateAssigned {
			return err
		}
		cur.State, cur.WorkerID, cur.AssignedAt, cur.Token = StateQueued, "", nil, ""
		return s.update(ctx, cur)
	})
	if err != nil {
		s.Log.Error("requeue run", "run", r.ID, "err", err)
	}
}

// spec is what the worker needs to start r, and the last message of the
// thread its prompt holds.
func (s *Service) spec(ctx context.Context, r Run) (protocol.RunSpec, int64, error) {
	none := protocol.RunSpec{}
	tm, err := s.team(ctx, r.TaskID)
	if err != nil {
		return none, 0, err
	}
	t, p := tm.task, tm.project
	persona, err := s.Config.Persona(ctx, r.Persona)
	if err != nil {
		return none, 0, err
	}
	thread, err := s.Tasks.Messages(ctx, t.ID, 0)
	if err != nil || len(thread) == 0 {
		return none, 0, err
	}
	prompt, err := renderPrompt(promptData{Task: t, Project: p, Persona: persona, Thread: transcript(thread), JobToken: r.Token})
	if err != nil {
		return none, 0, fmt.Errorf("%w: %w", err, core.ErrInvalid)
	}
	more, err := s.teamwork(ctx, tm, r.Persona)
	if err != nil {
		return none, 0, err
	}
	prompt += more
	if p.Operator {
		prompt += operatorBrief
	}
	if tm.flow != nil && r.Persona == tm.lead {
		brief, err := stepBrief(tm)
		if err != nil {
			return none, 0, fmt.Errorf("%w: %w", err, core.ErrInvalid)
		}
		prompt += brief
	}
	given, about, err := s.Knowledge.Give(ctx, r.ID, r.Persona, r.Agent, p.ID)
	if err != nil {
		return none, 0, err
	}
	prompt += about
	servers, about, err := s.MCPs.Give(ctx, r.ID, r.Persona, p.ID)
	if err != nil {
		return none, 0, err
	}
	prompt += about
	branchExists, err := s.branchStarted(ctx, t.ID, r)
	if err != nil {
		return none, 0, err
	}
	spec := protocol.RunSpec{
		RunID: r.ID, TaskID: t.ID, Persona: persona.Name, Agent: r.Agent, Model: r.Model,
		Effort: r.Effort, Env: r.Env, Prompt: prompt, JobToken: r.Token, Files: len(given) > 0,
	}
	for _, m := range servers {
		spec.MCPServers = append(spec.MCPServers, m.Name)
	}
	for _, repo := range p.Repos {
		// Another persona's branch starts from the lead's, which the
		// worker falls back from to the base when the forge lacks it.
		from := repo.BaseBranch
		if r.Persona != tm.lead {
			from = branch(tm, tm.lead)
		}
		b := protocol.Branch{Name: branch(tm, r.Persona), Create: !branchExists, From: from, Base: repo.BaseBranch}
		if branchExists {
			b.From = ""
		}
		spec.Repos = append(spec.Repos, protocol.Repo{URL: repo.URL, Branch: b})
	}
	return spec, thread[len(thread)-1].ID, nil
}

// branchStarted reports whether an earlier run of the persona on the
// task started, so that its branch may be there already.
func (s *Service) branchStarted(ctx context.Context, taskID int64, run Run) (bool, error) {
	rs, err := s.Store.ListRuns(ctx, taskID)
	for _, r := range rs {
		if r.ID != run.ID && r.Persona == run.Persona && r.StartedAt != nil {
			return true, err
		}
	}
	return false, err
}
