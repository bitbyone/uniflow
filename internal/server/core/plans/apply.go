package plans

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/core/threads"
)

// applying lets one plan be applied at a time: its steps reach Slack, and
// a plan applied twice at once would do them twice.
var applying sync.Mutex

// Propose keeps a plan for the person to take or leave, once it holds:
// one with concerns is refused with them.
func (s *Service) Propose(ctx context.Context, spec Spec, by string, threadID, runID int64) (Plan, Check, error) {
	c, err := s.Check(ctx, spec)
	if err != nil {
		return Plan{}, c, err
	}
	if len(c.Concerns) > 0 {
		return Plan{}, c, fmt.Errorf("the plan does not hold: %s: %w", strings.Join(c.Concerns, "; "), core.ErrInvalid)
	}
	p := Plan{Spec: spec, Summary: spec.Summary, State: StateProposed, By: by, ThreadID: threadID, RunID: runID, Results: []Result{}, CreatedAt: s.now()}
	err = s.commit(ctx, func(ctx context.Context) error {
		if err := s.store.CreatePlan(ctx, &p); err != nil {
			return err
		}
		core.OutboxFrom(ctx).Publish(core.LiveEvent{Kind: core.LivePlanUpdated, ID: p.ID})
		return s.record(ctx, p, "proposed")
	})
	return p, c, err
}

// LinkQuestion names the question a proposed plan waits on.
func (s *Service) LinkQuestion(ctx context.Context, id, questionID int64) error {
	return s.commit(ctx, func(ctx context.Context) error {
		p, err := s.store.LockPlan(ctx, id)
		if err != nil {
			return err
		}
		p.QuestionID = questionID
		return s.store.UpdatePlan(ctx, p)
	})
}

// Apply carries out a proposed plan, step by step, as long as it still
// holds; a step that fails stops it there, and the plan has failed.
func (s *Service) Apply(ctx context.Context, id int64, by string) (Plan, error) {
	applying.Lock()
	defer applying.Unlock()
	p, err := s.store.GetPlan(ctx, id)
	if err != nil {
		return p, err
	}
	if p.State != StateProposed {
		return p, fmt.Errorf("plan %d is %s already: %w", id, p.State, core.ErrConflict)
	}
	c, err := s.Check(ctx, p.Spec)
	if err != nil {
		return p, err
	}
	if len(c.Concerns) > 0 {
		return p, fmt.Errorf("plan %d no longer holds: %s: %w", id, strings.Join(c.Concerns, "; "), core.ErrConflict)
	}
	a := applier{s: s, channels: map[string]string{}, by: by}
	p.Results, p.State = []Result{}, StateApplied
	for i, raw := range p.Spec.Steps {
		r := a.step(ctx, i+1, raw)
		p.Results = append(p.Results, r)
		if r.Error != "" {
			p.State = StateFailed
			break
		}
	}
	return p, s.decide(ctx, p, by)
}

// Reject leaves a proposed plan undone.
func (s *Service) Reject(ctx context.Context, id int64, by string) (Plan, error) {
	p, err := s.store.GetPlan(ctx, id)
	if err != nil {
		return p, err
	}
	if p.State != StateProposed {
		return p, fmt.Errorf("plan %d is %s already: %w", id, p.State, core.ErrConflict)
	}
	p.State = StateRejected
	return p, s.decide(ctx, p, by)
}

func (s *Service) decide(ctx context.Context, p Plan, by string) error {
	now := s.now()
	p.DecidedBy, p.DecidedAt = by, &now
	return s.commit(ctx, func(ctx context.Context) error {
		cur, err := s.store.LockPlan(ctx, p.ID)
		if err != nil {
			return err
		}
		if cur.State != StateProposed {
			return fmt.Errorf("plan %d is %s already: %w", p.ID, cur.State, core.ErrConflict)
		}
		p.QuestionID = cur.QuestionID
		if err := s.store.UpdatePlan(ctx, p); err != nil {
			return err
		}
		core.OutboxFrom(ctx).Publish(core.LiveEvent{Kind: core.LivePlanUpdated, ID: p.ID})
		return s.record(ctx, p, string(p.State))
	})
}

// record keeps what became of a plan as an event of the thread it came
// from.
func (s *Service) record(ctx context.Context, p Plan, what string) error {
	if p.ThreadID == 0 {
		return nil
	}
	return s.threads.Record(ctx, threads.Event{ThreadID: p.ThreadID, RunID: p.RunID, Kind: threads.EventPlan, Actor: p.By, ActorKind: threads.AuthorAgent,
		Summary: fmt.Sprintf("plan %d %s: %s", p.ID, what, p.Summary),
		Data:    threads.EventData(map[string]any{"plan_id": p.ID, "state": p.State, "results": p.Results, "decided_by": p.DecidedBy})})
}

// applier carries out a plan's steps, keeping the channels it made or
// found by name, for the projects after them.
type applier struct {
	s        *Service
	channels map[string]string
	by       string
}

func (a *applier) step(ctx context.Context, n int, raw json.RawMessage) Result {
	var head struct {
		Kind string `json:"kind"`
	}
	_ = json.Unmarshal(raw, &head)
	r := Result{Step: n, Kind: head.Kind}
	var err error
	switch head.Kind {
	case KindChannel:
		var st ChannelStep
		_ = json.Unmarshal(raw, &st)
		r.Name = "#" + st.Name
		r.Action, r.ID, err = a.channel(ctx, st)
	case KindProject, KindRoom:
		var st ProjectStep
		_ = json.Unmarshal(raw, &st)
		r.Name = st.Name
		r.Action, r.ID, err = a.project(ctx, st)
	case KindThread:
		var st ThreadStep
		_ = json.Unmarshal(raw, &st)
		r.Name, r.Action = title(st.Text), ActionDo
		r.ID, err = a.thread(ctx, st)
	default:
		err = fmt.Errorf("no step is of kind %q", head.Kind)
	}
	if err != nil {
		r.Error = err.Error()
	}
	return r
}

func (a *applier) channel(ctx context.Context, st ChannelStep) (string, string, error) {
	ch := a.s.channels
	if ch == nil {
		return "", "", fmt.Errorf("uniflow is not connected to Slack")
	}
	id, ok, err := ch.FindChannel(ctx, st.Name)
	if err != nil {
		return "", "", err
	}
	action := ActionNone
	if !ok {
		if id, err = ch.CreateChannel(ctx, st.Name, st.Private); err != nil {
			return "", "", err
		}
		action = ActionAdd
	}
	a.channels[st.Name] = id
	if len(st.Invite) > 0 {
		if err := ch.Invite(ctx, id, st.Invite); err != nil {
			return action, id, err
		}
	}
	return action, id, nil
}

func (a *applier) project(ctx context.Context, st ProjectStep) (string, string, error) {
	ps, err := a.s.projects.List(ctx)
	if err != nil {
		return "", "", err
	}
	p, action := projects.Project{Name: st.Name, Room: st.Kind == KindRoom}, ActionAdd
	for _, x := range ps {
		if x.Name == st.Name {
			p, action = x, ActionChange
		}
	}
	if st.Env != nil {
		p.Env = *st.Env
	}
	if st.SlackChannel != nil {
		c := *st.SlackChannel
		if name, ok := strings.CutPrefix(c, "#"); ok {
			if c, ok = a.channels[name]; !ok {
				if a.s.channels == nil {
					return "", "", fmt.Errorf("uniflow is not connected to Slack to find #%s", name)
				}
				if c, ok, err = a.s.channels.FindChannel(ctx, name); err != nil {
					return "", "", err
				} else if !ok {
					return "", "", fmt.Errorf("there is no channel #%s", name)
				}
			}
		}
		p.SlackChannel = c
	}
	if st.Repos != nil {
		p.Repos = *st.Repos
	}
	if st.Lead != nil {
		p.Persona = *st.Lead
	}
	if st.Team != nil {
		p.Team = *st.Team
	}
	if st.DefaultFlow != nil {
		p.DefaultFlow = *st.DefaultFlow
	}
	saved, err := a.s.projects.Save(ctx, p)
	return action, strconv.FormatInt(saved.ID, 10), err
}

func (a *applier) thread(ctx context.Context, st ThreadStep) (string, error) {
	ps, err := a.s.projects.List(ctx)
	if err != nil {
		return "", err
	}
	for _, p := range ps {
		if p.Name == st.Project {
			t, err := a.s.threads.Open(ctx, threads.NewThread{ProjectID: p.ID, Text: st.Text, By: a.by, Lead: st.Lead, Flow: st.Flow})
			return strconv.FormatInt(t.ID, 10), err
		}
	}
	return "", fmt.Errorf("there is no project %s", st.Project)
}
