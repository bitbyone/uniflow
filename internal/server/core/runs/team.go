package runs

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/core/tasks"
)

// A project's team works a task: its lead, and the personas the lead
// brings in, each in runs of its own (ADR 0017).

// Addressee is the persona of the task's project a message starts by
// naming.
func (s *Service) Addressee(ctx context.Context, t tasks.Task, text string) (string, error) {
	p, err := s.Projects.Get(ctx, t.ProjectID)
	if err != nil {
		return "", fmt.Errorf("project of task %d: %w", t.ID, err)
	}
	name, ok := p.Addressee(text)
	if !ok {
		return "", nil
	}
	return name, nil
}

// team is a task with its project and the persona that leads it: the
// persona of the flow's step at work, if the task runs a flow.
type team struct {
	task    tasks.Task
	project projects.Project
	lead    string
	flow    *flowState
}

func (s *Service) team(ctx context.Context, taskID int64) (team, error) {
	t, err := s.Tasks.Get(ctx, taskID)
	if err != nil {
		return team{}, err
	}
	p, err := s.Projects.Get(ctx, t.ProjectID)
	if err != nil {
		return team{}, fmt.Errorf("project of task %d: %w", t.ID, err)
	}
	tm := team{task: t, project: p, lead: cmp.Or(t.Lead, p.Persona)}
	if tm.flow, err = s.flowOf(ctx, taskID); err != nil {
		return tm, err
	}
	if tm.flow != nil && tm.flow.step.Persona != "" {
		tm.lead = tm.flow.step.Persona
	}
	return tm, nil
}

// activeRunOf is the persona's run on the task that is still to do
// something.
func (s *Service) activeRunOf(ctx context.Context, taskID int64, persona string) (Run, bool, error) {
	rs, err := s.Store.ListRuns(ctx, taskID)
	if err != nil {
		return Run{}, false, err
	}
	for _, r := range rs {
		if r.Persona == persona && r.State.Active() {
			return r, true, nil
		}
	}
	return Run{}, false, nil
}

// activeRuns are the task's runs still to do something.
func (s *Service) activeRuns(ctx context.Context, taskID int64) ([]Run, error) {
	rs, err := s.Store.ListRuns(ctx, taskID)
	return slices.DeleteFunc(rs, func(r Run) bool { return !r.State.Active() }), err
}

// queue puts a persona to work on the task in a run of its own, with the
// project's env, and the model and effort given over the persona's.
func (s *Service) queue(ctx context.Context, taskID int64, env, persona, model, effort string) (Run, error) {
	ps, err := s.Config.Persona(ctx, persona)
	if err != nil {
		return Run{}, fmt.Errorf("persona %s: %w", persona, err)
	}
	r := Run{TaskID: taskID, Persona: ps.Name, State: StateQueued, Agent: ps.Agent, Model: cmp.Or(model, ps.Model),
		Effort: cmp.Or(effort, ps.Effort), Env: env}
	if err := s.Store.CreateRun(ctx, &r); err != nil {
		return r, err
	}
	if err := s.Tasks.Record(ctx, tasks.Event{TaskID: taskID, RunID: r.ID, Kind: tasks.EventRunQueued, Actor: "uniflow", ActorKind: tasks.AuthorSystem,
		Target: r.Persona, Summary: r.Persona + " queued", Data: tasks.EventData(map[string]any{"agent": r.Agent, "model": r.Model, "effort": r.Effort})}); err != nil {
		return r, err
	}
	out := core.OutboxFrom(ctx)
	out.Publish(core.LiveEvent{Kind: core.LiveRunUpdated, TaskID: taskID, ID: r.ID})
	out.After(s.Kick)
	return r, nil
}

// reach gets a message to a persona: the run at work is told it has
// unread messages; a persona with none gets one, whose prompt holds the
// thread.
func (s *Service) reach(ctx context.Context, tm team, persona, from string) error {
	r, ok, err := s.activeRunOf(ctx, tm.task.ID, persona)
	if err != nil {
		return err
	}
	if !ok {
		_, err := s.queue(ctx, tm.task.ID, tm.project.Env, persona, "", "")
		return err
	}
	if r.State != StateRunning {
		return nil // the prompt of a run yet to start holds the whole thread
	}
	unread, err := s.unread(ctx, r)
	if err != nil {
		return err
	}
	text, err := s.Config.Say(ctx, config.TextNotify, map[string]any{"From": from, "Unread": len(unread)})
	if err != nil {
		return err
	}
	if err := s.Store.AppendLogs(ctx, r.ID, []string{"[told] " + text}); err != nil {
		return err
	}
	core.OutboxFrom(ctx).Publish(core.LiveEvent{Kind: core.LiveRunLog, TaskID: r.TaskID, ID: r.ID})
	d := protocol.DeliverMessage{RunID: r.ID, Unread: len(unread), From: from, Text: text}
	s.after(ctx, "deliver", r, func(ctx context.Context) error { return s.Gateway.Deliver(ctx, r.WorkerID, d) })
	return nil
}

// delegate is the lead handing work to a persona of the team.
func (s *Service) delegate(ctx context.Context, r Run, from tasks.Author, a protocol.DelegateArgs) (string, error) {
	tm, err := s.team(ctx, r.TaskID)
	if err != nil {
		return "", err
	}
	to := strings.ToLower(strings.TrimSpace(a.To))
	switch {
	case tm.flow != nil && !tm.flow.step.Free:
		return "", fmt.Errorf("step %s of flow %s is not free: do it yourself", tm.flow.run.Step, tm.flow.run.Name)
	case r.Persona != tm.lead:
		return "", fmt.Errorf("only the lead, %s, hands work out; send_message them instead", tm.lead)
	case to == r.Persona:
		return "", fmt.Errorf("you cannot hand work to yourself")
	case !tm.project.Member(to):
		return "", fmt.Errorf("%s is not on the team; it is %s", a.To, strings.Join(tm.project.Team, ", "))
	case strings.TrimSpace(a.Brief) == "":
		return "", fmt.Errorf("delegate needs a brief")
	}
	err = s.commit(ctx, func(ctx context.Context) error {
		if _, err := s.Tasks.Note(ctx, r.TaskID, from, to, tasks.KindHandoff, a.Brief); err != nil {
			return err
		}
		return s.reach(ctx, tm, to, from.DisplayName)
	})
	return fmt.Sprintf("Handed to %s. What they do comes back to you as a message; end your turn when you have nothing else to do meanwhile.", to), err
}

// sendMessage is a persona writing to another at work on the task.
func (s *Service) sendMessage(ctx context.Context, r Run, from tasks.Author, a protocol.SendMessageArgs) (string, error) {
	tm, err := s.team(ctx, r.TaskID)
	if err != nil {
		return "", err
	}
	to := strings.ToLower(strings.TrimSpace(a.To))
	if to == "lead" {
		to = tm.lead
	}
	if to == r.Persona {
		return "", fmt.Errorf("you cannot write to yourself")
	}
	if strings.TrimSpace(a.Text) == "" {
		return "", fmt.Errorf("send_message needs a text")
	}
	if to != tm.lead {
		if _, ok, err := s.activeRunOf(ctx, r.TaskID, to); err != nil {
			return "", err
		} else if !ok {
			return "", fmt.Errorf("%s is not at work on the task; the lead brings personas in with delegate", a.To)
		}
	}
	err = s.commit(ctx, func(ctx context.Context) error {
		if _, err := s.Tasks.Note(ctx, r.TaskID, from, to, tasks.KindNote, a.Text); err != nil {
			return err
		}
		return s.reach(ctx, tm, to, from.DisplayName)
	})
	return "Sent to " + to + ".", err
}

// handBack ends the run of a persona other than the lead and gives the
// lead what came of it.
func (s *Service) handBack(ctx context.Context, tm team, r Run, from tasks.Author, kind tasks.MessageKind, text string) error {
	if _, err := s.Tasks.Note(ctx, r.TaskID, from, tm.lead, kind, text); err != nil {
		return err
	}
	return s.reach(ctx, tm, tm.lead, from.DisplayName)
}

// othersAtWork are the personas other than r's with a run still to do
// something.
func (s *Service) othersAtWork(ctx context.Context, r Run) ([]string, error) {
	active, err := s.activeRuns(ctx, r.TaskID)
	var out []string
	for _, a := range active {
		if a.Persona != r.Persona {
			out = append(out, a.Persona)
		}
	}
	return out, err
}

// branch is the branch a persona works the task on.
func branch(tm team, persona string) string {
	if persona == tm.lead {
		return fmt.Sprintf("uniflow/task-%d", tm.task.ID)
	}
	return fmt.Sprintf("uniflow/task-%d-%s", tm.task.ID, persona)
}

// teamwork is what a persona of a team is told of it, and with which
// text; none in a project without a team.
func (s *Service) teamwork(ctx context.Context, tm team, persona string) (config.TextKey, map[string]any, error) {
	// A flow's step that is not free hands nothing to the team.
	if len(tm.project.Team) == 0 || (tm.flow != nil && !tm.flow.step.Free && persona == tm.lead) {
		return "", nil, nil
	}
	var b strings.Builder
	for _, name := range tm.project.Members() {
		p, err := s.Config.Persona(ctx, name)
		if err != nil {
			return "", nil, fmt.Errorf("persona %s of project %s: %w", name, tm.project.Name, err)
		}
		role := ""
		if name == tm.lead {
			role = ", the lead"
		}
		if name == persona {
			role += ", you"
		}
		fmt.Fprintf(&b, "- %s (%s%s): %s\n", p.Name, p.DisplayName, role, cmp.Or(p.Description, "no description"))
	}
	if tm.project.Room {
		return config.TextRoomTeam, map[string]any{"Lead": tm.lead, "Leads": persona == tm.lead, "Team": strings.TrimSpace(b.String())}, nil
	}
	data := map[string]any{"Branch": branch(tm, persona), "Team": strings.TrimSpace(b.String())}
	if persona == tm.lead {
		return config.TextLead, data, nil
	}
	data["Lead"], data["LeadBranch"] = tm.lead, branch(tm, tm.lead)
	return config.TextMember, data, nil
}
