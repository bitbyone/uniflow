package app_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/knowledge"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/core/threads"
)

func TestCompanyAgentsWorkInRoomsAndTheOthersInProjects(t *testing.T) {
	f, _ := roomFixture(t)

	for _, p := range []projects.Project{
		{Name: "x", Env: "dev", Persona: "chief"},
		{Name: "x", Env: "dev", Persona: "engineer", Team: []string{"chief"}},
		{Name: "x", Env: "dev", Persona: "engineer", Room: true},
		{Name: "x", Env: "dev", Persona: "chief", Room: true, Repos: []projects.Repo{{URL: "https://x/a.git"}}},
	} {
		if _, err := f.d.Projects.Save(f.ctx, p); !errors.Is(err, core.ErrInvalid) {
			t.Errorf("%+v: got %v", p, err)
		}
	}
	room := f.project
	room.Room, room.Persona = false, "engineer"
	if _, err := f.d.Projects.Save(f.ctx, room); !errors.Is(err, core.ErrConflict) {
		t.Errorf("a room made a project: %v", err)
	}
	if _, err := f.d.Config.SavePersona(f.ctx, config.Persona{Name: "engineer", Agent: "claude", Company: true}); !errors.Is(err, core.ErrConflict) {
		t.Errorf("a persona of projects made a company agent: %v", err)
	}
}

func TestACompanyAgentStartsAThreadInAProjectAndHearsHowItEnds(t *testing.T) {
	f, _ := roomFixture(t)
	asked := f.open("Have a health endpoint added to demo")
	chief := f.gw.lastStart(t).RunID
	f.started(chief)

	res := f.call(chief, protocol.ToolStartThread, protocol.StartThreadArgs{Project: "demo", Text: "Add a health endpoint"})
	if !strings.Contains(res.Text, "is started in demo") {
		t.Fatalf("start_thread: %+v", res)
	}
	f.dispatch()
	run := f.gw.lastStart(t)
	made, err := f.d.Threads.Get(f.ctx, run.ThreadID)
	f.must(err)
	if made.FromThread != asked.ID || made.CreatedBy != "Chief" || made.Lead != "engineer" {
		t.Fatalf("thread %+v", made)
	}
	if first := f.messages(made.ID)[0]; first.Author.Kind != threads.AuthorAgent || first.Author.Name != "chief" {
		t.Fatalf("its first message %+v", first)
	}
	f.call(chief, protocol.ToolFinish, protocol.FinishArgs{Summary: "Started it"})
	runs := len(f.gw.starts)

	f.started(run.RunID)
	f.call(run.RunID, protocol.ToolFinish, protocol.FinishArgs{Summary: "Added in PR #7"})
	f.dispatch()

	ms := f.messages(asked.ID)
	last := ms[len(ms)-1]
	if last.Kind != threads.KindResult || last.To != "chief" || !strings.Contains(last.Text, "in demo, Add a health endpoint, is done:\nAdded in PR #7") {
		t.Fatalf("the room heard %+v", last)
	}
	// It is told, not woken: nothing is left to do.
	f.expectState(asked.ID, threads.StateDone)
	if len(f.gw.starts) != runs {
		t.Fatal("the company agent was started again by the result")
	}
}

func TestACompanyAgentAtWorkIsToldOfAResultAtOnce(t *testing.T) {
	f, _ := roomFixture(t)
	f.open("Have it added")
	chief := f.gw.lastStart(t).RunID
	f.started(chief)
	f.call(chief, protocol.ToolStartThread, protocol.StartThreadArgs{Project: "demo", Text: "Add it"})
	f.dispatch()
	run := f.gw.lastStart(t).RunID
	f.started(run)

	f.call(run, protocol.ToolFinish, protocol.FinishArgs{Summary: "Added"})

	if got := f.call(chief, protocol.ToolReadMessages, protocol.ReadMessagesArgs{}).Text; !strings.Contains(got, "Added") {
		t.Fatalf("read_messages: %q", got)
	}
}

func TestACompanyAgentSeesAllProjectsAndKnowledge(t *testing.T) {
	f, _ := roomFixture(t)
	ps, _ := f.d.Projects.List(f.ctx)
	made, err := f.d.Threads.Open(f.ctx, threads.NewThread{ProjectID: ps[0].ID, Text: "Add dark mode", By: "jan"})
	f.must(err)
	doc, err := f.d.Knowledge.Write(f.ctx, knowledge.Item{Kind: knowledge.Doc, Name: "Billing", ProjectID: ps[0].ID}, "Monthly, in advance.")
	f.must(err)
	f.open("How do we stand?")
	run := f.gw.lastStart(t).RunID
	f.started(run)

	if got := f.call(run, protocol.ToolListThreads, protocol.ListThreadsArgs{Project: "demo"}).Text; !strings.Contains(got, "Add dark mode") || strings.Contains(got, "How do we stand?") {
		t.Errorf("list_threads: %s", got)
	}
	if got := f.call(run, protocol.ToolReadThread, protocol.ReadThreadArgs{Thread: made.ID}).Text; !strings.Contains(got, "of project demo") || !strings.Contains(got, "jan (human): Add dark mode") {
		t.Errorf("read_thread: %s", got)
	}
	if got := f.call(run, protocol.ToolReadKnowledge, protocol.ReadKnowledgeArgs{}).Text; !strings.Contains(got, "doc · Billing.md") {
		t.Errorf("all knowledge: %s", got)
	}
	if got := f.call(run, protocol.ToolReadKnowledge, protocol.ReadKnowledgeArgs{Item: doc.ID}).Text; !strings.Contains(got, "Monthly, in advance.") {
		t.Errorf("the document: %s", got)
	}
}

func TestARoomIsNoPlaceForAProjectsThread(t *testing.T) {
	f, _ := roomFixture(t)
	f.open("Do it here")
	run := f.gw.lastStart(t).RunID
	f.started(run)

	if why := f.callErr(run, protocol.ToolStartThread, protocol.StartThreadArgs{Project: "all-hands", Text: "x"}); !strings.Contains(why, "is a room") {
		t.Errorf("start_thread in a room: %s", why)
	}
	why := f.callErr(run, protocol.ToolProposePlan, planArgs(t, `{"kind": "uniflow.plan/v1", "summary": "x", "steps": [
		{"kind": "uniflow.room/v1", "name": "product", "env": "dev", "lead": "engineer"},
		{"kind": "uniflow.project/v1", "name": "y", "env": "dev", "lead": "chief"},
		{"kind": "uniflow.room/v1", "name": "demo", "lead": "chief"}]}`))
	for _, want := range []string{"engineer works in projects; a room takes company agents", "chief is a company agent, and works in rooms only", "demo is a project, not a room"} {
		if !strings.Contains(why, want) {
			t.Errorf("no %q in %s", want, why)
		}
	}
}

func TestAPlanMakesARoom(t *testing.T) {
	f, _ := roomFixture(t)
	spec := planArgs(t, `{"kind": "uniflow.plan/v1", "summary": "x", "steps": [
		{"kind": "uniflow.slack-channel/v1", "name": "product"},
		{"kind": "uniflow.room/v1", "name": "product", "env": "dev", "slack_channel": "#product", "lead": "chief"}]}`)
	thread := f.open("Make a room for product")
	run := f.gw.lastStart(t).RunID
	f.started(run)
	f.call(run, protocol.ToolProposePlan, spec)

	f.must(f.d.Threads.Answer(f.ctx, f.openQuestion(thread.ID).ID, "Apply", "jan"))

	p, err := f.d.Projects.BySlackChannel(f.ctx, "CPRODUCT")
	f.must(err)
	if !p.Room || p.Persona != "chief" {
		t.Fatalf("room %+v", p)
	}
}
