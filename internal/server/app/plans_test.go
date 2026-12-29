package app_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/plans"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/core/threads"
)

// fakeChannels is Slack's channels.
type fakeChannels struct {
	made    map[string]string
	invited map[string][]string
}

func (c *fakeChannels) FindChannel(_ context.Context, name string) (string, bool, error) {
	id, ok := c.made[name]
	return id, ok, nil
}

func (c *fakeChannels) CreateChannel(_ context.Context, name string, _ bool) (string, error) {
	c.made[name] = "C" + strings.ToUpper(name)
	return c.made[name], nil
}

func (c *fakeChannels) Invite(_ context.Context, id string, people []string) error {
	c.invited[id] = append(c.invited[id], people...)
	return nil
}

func (c *fakeChannels) Channel(_ context.Context, id string) (plans.Channel, error) {
	return plans.Channel{ID: id, Name: "in-" + id, Member: true}, nil
}
func (c *fakeChannels) People(context.Context) ([]plans.Someone, error) { return nil, nil }

// roomFixture is the fixture in a room led by a company agent, chief, with
// its project demo beside it and Slack connected.
func roomFixture(t *testing.T) (*fixture, *fakeChannels) {
	f := newFixture(t)
	_, err := f.d.Config.SavePersona(f.ctx, config.Persona{Name: "chief", DisplayName: "Chief", Agent: "claude", Company: true})
	f.must(err)
	p, err := f.d.Projects.Save(f.ctx, projects.Project{Name: "all-hands", Env: "dev", Persona: "chief", Room: true})
	f.must(err)
	f.project = p
	ch := &fakeChannels{made: map[string]string{}, invited: map[string][]string{}}
	f.d.Plans.SetChannels(ch)
	f.worker("w1", 4)
	return f, ch
}

const paymentsPlan = `{"kind": "uniflow.plan/v1", "summary": "Project payments with its channel", "concerns": [], "steps": [
  {"kind": "uniflow.slack-channel/v1", "name": "payments", "invite": ["jan"]},
  {"kind": "uniflow.project/v1", "name": "payments", "env": "dev", "slack_channel": "#payments",
   "repos": [{"url": "https://github.com/example/payments.git", "base_branch": "main"}], "lead": "engineer"},
  {"kind": "uniflow.thread/v1", "project": "payments", "text": "Set CI up"}]}`

func planArgs(t *testing.T, plan string) protocol.PlanArgs {
	var m map[string]any
	if err := json.Unmarshal([]byte(plan), &m); err != nil {
		t.Fatal(err)
	}
	return protocol.PlanArgs{Plan: m}
}

func TestACompanyAgentProposesAPlanThePersonAppliesFromTheThread(t *testing.T) {
	f, ch := roomFixture(t)
	thread := f.open("Make me a project payments")
	run := f.gw.lastStart(t)
	f.started(run.RunID)
	if !strings.Contains(run.Prompt, "# You work for the whole company") {
		t.Fatalf("the company agent's prompt:\n%s", run.Prompt)
	}

	if res := f.call(run.RunID, protocol.ToolUniflowState, protocol.StateArgs{}); !strings.Contains(res.Text, `"uniflow.project/v1"`) || !strings.Contains(res.Text, `"dev"`) {
		t.Fatalf("state:\n%s", res.Text)
	}
	if res := f.call(run.RunID, protocol.ToolCheckPlan, planArgs(t, paymentsPlan)); !strings.Contains(res.Text, `"action": "add"`) || !strings.Contains(res.Text, `"concerns": []`) {
		t.Fatalf("check:\n%s", res.Text)
	}
	if res := f.call(run.RunID, protocol.ToolProposePlan, planArgs(t, paymentsPlan)); res != nil {
		t.Fatalf("propose_plan answered before the person did: %+v", res)
	}
	q := f.openQuestion(thread.ID)
	if !strings.Contains(q.Text, "add project *payments*: env dev") || len(q.Options) != 2 {
		t.Fatalf("question %+v", q)
	}

	f.must(f.d.Threads.Answer(f.ctx, q.ID, "Apply", "jan"))

	got := f.gw.lastResult(t)
	if !strings.Contains(got.Text, "The person applied plan") || !strings.Contains(got.Text, "add uniflow.project/v1 payments") {
		t.Fatalf("tool result %+v", got)
	}
	ps, _ := f.d.Projects.List(f.ctx)
	var made projects.Project
	for _, p := range ps {
		if p.Name == "payments" {
			made = p
		}
	}
	if made.SlackChannel != "CPAYMENTS" || made.Persona != "engineer" || ch.invited["CPAYMENTS"][0] != "jan" {
		t.Fatalf("project %+v, invited %v", made, ch.invited)
	}
	ts, _ := f.d.Threads.List(f.ctx, threads.Filter{ProjectID: made.ID})
	if len(ts) != 1 || ts[0].Title != "Set CI up" {
		t.Fatalf("threads of payments %+v", ts)
	}
	all, _ := f.d.Plans.List(f.ctx)
	if all[0].State != plans.StateApplied || all[0].DecidedBy != "jan" {
		t.Fatalf("plan %+v", all[0])
	}
}

func TestAPlanThatDoesNotHoldIsRefusedWithWhy(t *testing.T) {
	f, _ := roomFixture(t)
	f.open("Make me a project")
	run := f.gw.lastStart(t)
	f.started(run.RunID)

	why := f.callErr(run.RunID, protocol.ToolProposePlan, planArgs(t, `{"kind": "uniflow.plan/v1", "summary": "x", "steps": [
		{"kind": "uniflow.project/v1", "name": "x", "env": "nowhere", "lead": "nobody"},
		{"kind": "uniflow.thread/v1", "project": "y", "text": "go"},
		{"kind": "uniflow.repo/v1"}]}`))

	for _, want := range []string{"env nowhere is on no worker", "there is no persona nobody", "there is no project y", `no step is of kind "uniflow.repo/v1"`} {
		if !strings.Contains(why, want) {
			t.Errorf("no %q in %s", want, why)
		}
	}
}

func TestAPersonWhoWritesBackLeavesThePlanUndone(t *testing.T) {
	f, _ := roomFixture(t)
	thread := f.open("Make me a project payments")
	run := f.gw.lastStart(t)
	f.started(run.RunID)
	f.call(run.RunID, protocol.ToolProposePlan, planArgs(t, paymentsPlan))

	_, err := f.d.Threads.Post(f.ctx, thread.ID, "Call it billing instead", "jan", "")
	f.must(err)

	if got := f.gw.lastResult(t); !strings.Contains(got.Text, "did not apply the plan, and wrote: Call it billing instead") {
		t.Fatalf("tool result %+v", got)
	}
	ps, _ := f.d.Projects.List(f.ctx)
	if len(ps) != 2 {
		t.Fatalf("a project was made: %+v", ps)
	}
}

func TestOnlyCompanyAgentsPlan(t *testing.T) {
	f := newFixture(t)
	f.worker("w1", 1)
	f.open("Make me a project")
	run := f.gw.lastStart(t)
	f.started(run.RunID)

	if why := f.callErr(run.RunID, protocol.ToolUniflowState, protocol.StateArgs{}); !strings.Contains(why, "only company agents, in a room") {
		t.Fatalf("refused with %q", why)
	}
}
