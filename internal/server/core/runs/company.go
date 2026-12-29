package runs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/plans"
	"github.com/bitbyone/uniflow/internal/server/core/threads"
)

// Company agents work in rooms, outside the projects: they see all of
// uniflow, start threads in projects, whose end their own thread hears of, and
// plan uniflow's configuration, which the person applies, never an agent
// (ADR 0020, ADR 0029).

// The answers to a plan proposed.
const (
	applyPlan  = "Apply"
	rejectPlan = "Reject"
)

func (s *Service) companyTool(ctx context.Context, r Run, from threads.Author, c protocol.ToolCall) (string, bool, error) {
	tm, err := s.team(ctx, r.ThreadID)
	if err != nil {
		return "", false, err
	}
	if !tm.project.Room {
		return "", false, fmt.Errorf("only company agents, in a room, have %s", c.Tool)
	}
	var text string
	switch c.Tool {
	case protocol.ToolUniflowState:
		text, err = s.uniflowState(ctx)
	case protocol.ToolListThreads:
		text, err = with(c, func(a protocol.ListThreadsArgs) (string, error) { return s.listThreads(ctx, a) })
	case protocol.ToolReadThread:
		text, err = with(c, func(a protocol.ReadThreadArgs) (string, error) { return s.readThread(ctx, a.Thread) })
	case protocol.ToolReadKnowledge:
		text, err = with(c, func(a protocol.ReadKnowledgeArgs) (string, error) { return s.readKnowledge(ctx, a.Item) })
	case protocol.ToolStartThread:
		text, err = with(c, func(a protocol.StartThreadArgs) (string, error) { return s.startThread(ctx, r, from, a) })
	default:
		return s.planTool(ctx, r, from, c)
	}
	return text, false, err
}

// with reads a call's arguments and serves it.
func with[A any](c protocol.ToolCall, f func(A) (string, error)) (string, error) {
	var a A
	if err := decode(c.Args, &a); err != nil {
		return "", err
	}
	return f(a)
}

func (s *Service) planTool(ctx context.Context, r Run, from threads.Author, c protocol.ToolCall) (string, bool, error) {
	var a protocol.PlanArgs
	if err := decode(c.Args, &a); err != nil {
		return "", false, err
	}
	raw, _ := json.Marshal(a.Plan)
	spec, err := plans.Decode(raw)
	if err != nil {
		return "", false, err
	}
	if c.Tool == protocol.ToolCheckPlan {
		check, err := s.Plans.Check(ctx, spec)
		if err != nil {
			return "", false, err
		}
		out, _ := json.MarshalIndent(check, "", "  ")
		return string(out), false, nil
	}
	p, check, err := s.Plans.Propose(ctx, spec, from.Name, r.ThreadID, r.ID)
	if err != nil {
		return "", false, err
	}
	err = s.commit(ctx, func(ctx context.Context) error {
		q, err := s.Threads.Ask(ctx, r.ThreadID, r.ID, c.CallID, from, planText(p, check),
			[]threads.Option{{Label: applyPlan, Detail: "uniflow does it, step by step"}, {Label: rejectPlan, Detail: "nothing changes"}})
		if err != nil {
			return err
		}
		return s.Plans.LinkQuestion(ctx, p.ID, q.ID)
	})
	return "", err == nil, err
}

// MayAnswer reports whether a Slack user may give an answer: a plan is
// applied by its approvers alone, when some are named.
func (s *Service) MayAnswer(ctx context.Context, questionID int64, answer, slackUser string) (bool, string, error) {
	if strings.TrimSpace(answer) != applyPlan {
		return true, "", nil
	}
	if _, err := s.Plans.ByQuestion(ctx, questionID); errors.Is(err, core.ErrNotFound) {
		return true, "", nil
	} else if err != nil {
		return false, "", err
	}
	ok, names, err := s.Config.MayApprove(ctx, slackUser)
	if err != nil || ok {
		return ok, "", err
	}
	return false, "Only " + strings.Join(names, ", ") + " may apply a plan.", nil
}

// planText is a plan as the person decides on it: its summary and what
// each step changes.
func planText(p plans.Plan, c plans.Check) string {
	var b strings.Builder
	fmt.Fprintf(&b, "*Plan %d:* %s\n", p.ID, p.Summary)
	for _, ch := range c.Changes {
		fmt.Fprintf(&b, "%d. %s %s *%s*", ch.Step, ch.Action, strings.TrimSuffix(strings.TrimPrefix(ch.Kind, "uniflow."), "/v1"), ch.Name)
		var fs []string
		for _, f := range ch.Fields {
			if f.From != "" {
				fs = append(fs, fmt.Sprintf("%s %s → %s", f.Name, f.From, f.To))
			} else {
				fs = append(fs, fmt.Sprintf("%s %s", f.Name, f.To))
			}
		}
		if len(fs) > 0 {
			b.WriteString(": " + strings.Join(fs, "; "))
		}
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

// uniflowState is what a company agent answers and plans from.
func (s *Service) uniflowState(ctx context.Context) (string, error) {
	state, err := s.Plans.State(ctx)
	if err != nil {
		return "", err
	}
	personas, err := s.Config.Personas(ctx)
	if err != nil {
		return "", err
	}
	type persona struct {
		Name, DisplayName, Description, Agent, Model, Effort string
		Company                                              bool
	}
	ps := []persona{}
	for _, p := range personas {
		ps = append(ps, persona{p.Name, p.DisplayName, p.Description, p.Agent, p.Model, p.Effort, p.Company})
	}
	workers, err := s.Fleet.List(ctx)
	if err != nil {
		return "", err
	}
	envs := map[string][]string{}
	for _, w := range workers {
		for _, e := range w.Status.Machine.Envs {
			if w.Approved && e.Kit != "" {
				envs[e.Name] = append(envs[e.Name], w.ID)
			}
		}
	}
	projects, err := s.Projects.List(ctx)
	if err != nil {
		return "", err
	}
	flows := map[string][]string{}
	for _, p := range projects {
		for _, f := range p.Flows {
			flows[p.Name] = append(flows[p.Name], f.Name)
		}
	}
	out, _ := json.MarshalIndent(map[string]any{"state": state, "personas": ps, "envs_on_workers": envs, "flows_by_project": flows,
		"slack_connected": s.Plans.SlackConnected()}, "", "  ")
	return string(out), nil
}

// planAnswered carries out what the person answered to a plan, once the
// answer is kept, and tells the agent that proposed it.
func (s *Service) planAnswered(ctx context.Context, q threads.Question, p plans.Plan, r Run) {
	run := func() {
		ctx := context.WithoutCancel(ctx)
		var text string
		switch q.Answer {
		case applyPlan:
			done, err := s.Plans.Apply(ctx, p.ID, q.AnsweredBy)
			text = applied(done, err)
		case rejectPlan:
			_, err := s.Plans.Reject(ctx, p.ID, q.AnsweredBy)
			text = "The person rejected the plan; nothing changed."
			if err != nil {
				text = "The plan was not rejected: " + err.Error()
			}
		default:
			_, _ = s.Plans.Reject(ctx, p.ID, q.AnsweredBy)
			text = "The person did not apply the plan, and wrote: " + q.Answer + "\nChange it as they say, check it, and propose it again."
		}
		if r.State.OnWorker() {
			res := protocol.ToolResult{CallID: q.CallID, Text: text}
			if err := s.Gateway.ToolResult(ctx, r.WorkerID, res); err != nil {
				s.Log.Warn("send to worker", "what", "plan result", "run", r.ID, "err", err)
			}
		}
	}
	// Applying reaches Slack and the configuration, out of the answer's
	// transaction.
	s.after(ctx, "plan", r, func(context.Context) error { run(); return nil })
}

func applied(p plans.Plan, err error) string {
	if err != nil {
		return "The plan was not applied: " + err.Error()
	}
	var b strings.Builder
	fmt.Fprintf(&b, "The person applied plan %d; it %s.\n", p.ID, p.State)
	for _, r := range p.Results {
		fmt.Fprintf(&b, "%d. %s %s %s", r.Step, r.Action, r.Kind, r.Name)
		if r.ID != "" {
			b.WriteString(" (" + r.ID + ")")
		}
		if r.Error != "" {
			b.WriteString(": failed: " + r.Error)
		}
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n")
}
