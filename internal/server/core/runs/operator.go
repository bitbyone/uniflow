package runs

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core/plans"
	"github.com/bitbyone/uniflow/internal/server/core/tasks"
)

// The agents of uniflow's control project plan its configuration: they
// read it, check plans and propose them; the person applies them, never
// an agent (ADR 0020).

// The answers to a plan proposed.
const (
	applyPlan  = "Apply"
	rejectPlan = "Reject"
)

func (s *Service) planTool(ctx context.Context, r Run, from tasks.Author, c protocol.ToolCall) (string, bool, error) {
	tm, err := s.team(ctx, r.TaskID)
	if err != nil {
		return "", false, err
	}
	if !tm.project.Operator {
		return "", false, fmt.Errorf("only the agents of uniflow's control project plan its configuration")
	}
	if c.Tool == protocol.ToolUniflowState {
		text, err := s.uniflowState(ctx)
		return text, false, err
	}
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
	p, check, err := s.Plans.Propose(ctx, spec, from.Name, r.TaskID, r.ID)
	if err != nil {
		return "", false, err
	}
	err = s.commit(ctx, func(ctx context.Context) error {
		q, err := s.Tasks.Ask(ctx, r.TaskID, r.ID, c.CallID, from, planText(p, check),
			[]tasks.Option{{Label: applyPlan, Detail: "uniflow does it, step by step"}, {Label: rejectPlan, Detail: "nothing changes"}})
		if err != nil {
			return err
		}
		return s.Plans.LinkQuestion(ctx, p.ID, q.ID)
	})
	return "", err == nil, err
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

// uniflowState is what an operator plans from.
func (s *Service) uniflowState(ctx context.Context) (string, error) {
	state, err := s.Plans.State(ctx)
	if err != nil {
		return "", err
	}
	personas, err := s.Config.Personas(ctx)
	if err != nil {
		return "", err
	}
	type persona struct{ Name, DisplayName, Description, Agent, Model, Effort string }
	ps := []persona{}
	for _, p := range personas {
		ps = append(ps, persona{p.Name, p.DisplayName, p.Description, p.Agent, p.Model, p.Effort})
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
func (s *Service) planAnswered(ctx context.Context, q tasks.Question, p plans.Plan, r Run) {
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

// operatorBrief tells an agent of the control project how it plans.
const operatorBrief = `

# You run uniflow
This is uniflow's control project: you change uniflow's configuration for the person, by plans, which the person applies. You never change it yourself.
1. Call uniflow_state to see uniflow as it is: its projects, personas, envs on the workers and flows.
2. Write a plan, a uniflow.plan/v1 spec, of what the person asked, and call check_plan; fix what it says does not hold.
3. Call propose_plan: the person sees what each step changes and applies it or not; the tool waits and says what came of it. Then tell the person, and finish.
Ask the person (ask_human) what they did not say and you cannot know, such as a repository's address; take uniflow's defaults for the rest.

A plan:
{"kind": "uniflow.plan/v1", "summary": "one line of what it does", "concerns": [], "steps": [...]}
Its steps are done in order, each the state an object is to be in:
- {"kind": "uniflow.slack-channel/v1", "name": "payments", "private": false, "invite": ["<the person's name>"]}: a Slack channel, made unless it is there.
- {"kind": "uniflow.project/v1", "name": "payments", "env": "personal", "slack_channel": "#payments", "repos": [{"url": "https://github.com/org/repo", "base_branch": "main"}], "lead": "engineer", "team": ["reviewer"], "default_flow": ""}: a project, made if none has its name, else changed in the fields given and left as it is in the others. A new one needs env and lead. slack_channel is a channel's ID, or #name for one the plan makes or there is.
- {"kind": "uniflow.task/v1", "project": "payments", "text": "what to do", "lead": "", "flow": ""}: a task started in a project.
`
