package slack_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/plans"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/core/threads"
	"github.com/bitbyone/uniflow/internal/server/slack"
)

func (f *fixture) room() {
	f.t.Helper()
	_, err := f.d.Config.SavePersona(f.ctx, config.Persona{Name: "chief", DisplayName: "Chief", Agent: "claude", Company: true})
	f.must(err)
	_, err = f.d.Projects.Save(f.ctx, projects.Project{Name: "all-hands", SlackChannel: "CR", Env: "dev", Persona: "chief", Room: true})
	f.must(err)
}

func TestInARoomOnlyWhatIsSaidToUniflowOpensAThread(t *testing.T) {
	f := newFixture(t)
	f.room()
	for i, m := range []struct{ text, title string }{
		{"lunch?", ""},
		{"the chief said so", ""},
		{"<@UBOT> how do we stand?", "how do we stand?"},
		{"Chief: how do we stand?", "Chief: how do we stand?"},
	} {
		ts := fmt.Sprintf("%d.1", i+1)
		f.must(f.slack.HandleMessage(f.ctx, slack.Incoming{Channel: "CR", User: "U1", Text: m.text, TS: ts}))

		got, err := f.d.Threads.BySlack(f.ctx, "CR", ts)
		if (err == nil) != (m.title != "") || got.Title != m.title {
			t.Errorf("%q: thread %q, %v", m.text, got.Title, err)
		}
	}
}

func TestARenamedAgentIsCalledByItsNewName(t *testing.T) {
	f := newFixture(t)
	f.room()
	_, err := f.d.Config.SavePersona(f.ctx, config.Persona{Name: "chief", DisplayName: "Boss", Agent: "claude", Company: true})
	f.must(err)
	for i, text := range []string{"Boss: how do we stand?", "chief: how do we stand?"} {
		ts := fmt.Sprintf("%d.1", i+1)
		f.must(f.slack.HandleMessage(f.ctx, slack.Incoming{Channel: "CR", User: "U1", Text: text, TS: ts}))
		if thread, err := f.d.Threads.BySlack(f.ctx, "CR", ts); err != nil || thread.Lead != "chief" {
			t.Errorf("%q: %+v, %v", text, thread, err)
		}
	}
}

func TestAHandoffSaysTheNamePeopleKnow(t *testing.T) {
	f := newFixture(t)
	f.room()
	_, err := f.d.Config.SavePersona(f.ctx, config.Persona{Name: "product", DisplayName: "Ideas", Agent: "claude", Company: true})
	f.must(err)
	room, err := f.d.Projects.BySlackChannel(f.ctx, "CR")
	f.must(err)
	room.Team = []string{"product"}
	_, err = f.d.Projects.Save(f.ctx, room)
	f.must(err)
	f.must(f.slack.HandleMessage(f.ctx, slack.Incoming{Channel: "CR", User: "U1", Text: "<@UBOT> what next?", TS: "1.1"}))
	thread, _ := f.d.Threads.BySlack(f.ctx, "CR", "1.1")
	_, err = f.d.Runs.ToolCall(f.ctx, "w1", protocol.ToolCall{CallID: "c1", RunID: f.startRun(thread.ID), Tool: protocol.ToolDelegate,
		Args: json.RawMessage(`{"to":"product","brief":"Weigh it"}`)})
	f.must(err)

	f.syncAll(thread.ID)

	f.api.find(t, ":arrow_right: *Ideas*, over to you:\nWeigh it")
}

func TestUniflowCalledIntoAThreadReadsIt(t *testing.T) {
	f := newFixture(t)
	f.room()
	f.must(f.slack.HandleMessage(f.ctx, slack.Incoming{Channel: "CR", User: "U2", Text: "Yes, in January", TS: "50.2", ThreadTS: "50.1"}))
	if ts, _ := f.d.Threads.List(f.ctx, threads.Filter{}); len(ts) != 0 {
		t.Fatalf("threads %+v", ts)
	}

	f.must(f.slack.HandleMessage(f.ctx, slack.Incoming{Channel: "CR", User: "U1", Text: "<@UBOT> what do you think?", TS: "50.3", ThreadTS: "50.1"}))

	thread, err := f.d.Threads.BySlack(f.ctx, "CR", "50.1")
	f.must(err)
	ms, _ := f.d.Threads.Messages(f.ctx, thread.ID, 0)
	if thread.Title != "what do you think?" || ms[0].SlackTS != "50.3" ||
		!strings.HasSuffix(ms[0].Text, "The thread so far:\nJan: Shall we do billing first?\nEva: Yes, in January") {
		t.Fatalf("thread %q, first message %+v", thread.Title, ms[0])
	}
}

func TestOnlyAnApproverAppliesAPlanFromSlack(t *testing.T) {
	f := newFixture(t)
	f.room()
	f.must(f.d.Config.SetApprovers(f.ctx, []config.Approver{{SlackUser: "U1", Name: "Jan"}}))
	f.must(f.slack.HandleMessage(f.ctx, slack.Incoming{Channel: "CR", User: "U2", Text: "<@UBOT> make a project", TS: "1.1"}))
	thread, _ := f.d.Threads.BySlack(f.ctx, "CR", "1.1")
	run := f.startRun(thread.ID)
	_, err := f.d.Runs.ToolCall(f.ctx, "w1", protocol.ToolCall{CallID: "c1", RunID: run, Tool: protocol.ToolProposePlan,
		Args: json.RawMessage(`{"plan":{"kind":"uniflow.plan/v1","summary":"x","steps":[{"kind":"uniflow.project/v1","name":"new","env":"dev","lead":"engineer"}]}}`)})
	f.must(err)
	qs, _ := f.d.Threads.Questions(f.ctx, thread.ID)
	if len(qs) != 1 {
		t.Fatalf("questions %+v", qs)
	}
	apply := fmt.Sprintf("%d|Apply", qs[0].ID)
	state := func() plans.State { ps, _ := f.d.Plans.List(f.ctx); return ps[0].State }

	f.must(f.slack.HandleAction(f.ctx, "uniflow_answer_0", apply, "U2"))
	f.must(f.slack.HandleMessage(f.ctx, slack.Incoming{Channel: "CR", User: "U2", Text: " Apply ", TS: "1.2", ThreadTS: "1.1"}))
	if state() != plans.StateProposed || len(f.api.whispers) != 2 || !strings.Contains(f.api.whispers[0].Get("text"), "Only Jan may apply") {
		t.Fatalf("plan %s, told %v", state(), f.api.whispers)
	}

	f.must(f.slack.HandleAction(f.ctx, "uniflow_answer_0", apply, "U1"))
	if state() != plans.StateApplied {
		t.Fatalf("plan %s", state())
	}
}
