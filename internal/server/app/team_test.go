package app_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/threads"
)

// teamFixture is a project led by the engineer, with an architect and a
// reviewer on its team, and a worker with room for all.
func teamFixture(t *testing.T) *fixture {
	f := newFixture(t)
	for _, name := range []string{"architect", "reviewer"} {
		p := config.DefaultPersona()
		p.Name, p.DisplayName, p.Description = name, strings.ToUpper(name[:1])+name[1:], "the "+name
		_, err := f.d.Config.SavePersona(f.ctx, p)
		f.must(err)
	}
	f.project.Team = []string{"architect", "reviewer"}
	p, err := f.d.Projects.Save(f.ctx, f.project)
	f.must(err)
	f.project = p
	f.worker("w1", 4)
	return f
}

// callErr is a tool call the server refuses, and why.
func (f *fixture) callErr(runID int64, tool string, args any) string {
	f.t.Helper()
	raw, _ := json.Marshal(args)
	f.calls++
	res, err := f.d.Runs.ToolCall(f.ctx, "w1", protocol.ToolCall{CallID: "call-x", RunID: runID, Tool: tool, Args: raw})
	f.must(err)
	if res == nil || res.Error == "" {
		f.t.Fatalf("%s was not refused: %+v", tool, res)
	}
	return res.Error
}

func TestALeadHandsWorkToItsTeamAndGetsWhatCameOfIt(t *testing.T) {
	f := teamFixture(t)
	thread := f.open("Build the login page")
	lead := f.gw.lastStart(t)
	branch := fmt.Sprintf("uniflow/thread-%d", thread.ID)
	if lead.Persona != "engineer" || lead.Repos[0].Branch.Name != branch ||
		!strings.Contains(lead.Prompt, "You lead this thread") || !strings.Contains(lead.Prompt, "- reviewer (Reviewer): the reviewer") {
		t.Fatalf("lead's run: %s %+v\n%s", lead.Persona, lead.Repos[0].Branch, lead.Prompt)
	}
	f.started(lead.RunID)

	f.call(lead.RunID, protocol.ToolDelegate, protocol.DelegateArgs{To: "reviewer", Brief: "Review the login form"})
	f.dispatch()

	rev := f.gw.lastStart(t)
	if b := rev.Repos[0].Branch; rev.Persona != "reviewer" || b.Name != branch+"-reviewer" || b.From != branch || b.Base != "main" {
		t.Fatalf("reviewer's run: %s %+v", rev.Persona, b)
	}
	if !strings.Contains(rev.Prompt, "engineer leads this thread and brought you in") || !strings.Contains(rev.Prompt, "→ reviewer (handing work over): Review the login form") {
		t.Fatalf("reviewer's prompt:\n%s", rev.Prompt)
	}
	f.must(f.d.Runs.RunStarted(f.ctx, "w1", protocol.RunStarted{RunID: rev.RunID}))

	if why := f.callErr(lead.RunID, protocol.ToolFinish, protocol.FinishArgs{Summary: "done"}); !strings.Contains(why, "reviewer still at work") {
		t.Fatalf("lead finished with the reviewer at work: %s", why)
	}

	f.call(rev.RunID, protocol.ToolFinish, protocol.FinishArgs{Summary: "Looks good"})

	if d := f.gw.delivers[len(f.gw.delivers)-1]; d.RunID != lead.RunID || d.Unread != 1 || d.From != "Reviewer" {
		t.Fatalf("delivered %+v", d)
	}
	f.expectState(thread.ID, threads.StateRunning)
	if res := f.call(lead.RunID, protocol.ToolReadMessages, protocol.ReadMessagesArgs{}); !strings.Contains(res.Text, "Reviewer (agent) → engineer (what came of it): Looks good") {
		t.Fatalf("lead read %q", res.Text)
	}
	f.call(lead.RunID, protocol.ToolFinish, protocol.FinishArgs{Summary: "Login page, reviewed"})
	f.expectState(thread.ID, threads.StateDone)
}

func TestTheFirstMessageNamesTheLead(t *testing.T) {
	f := teamFixture(t)

	thread := f.open("architect: sketch the API")

	if s := f.gw.lastStart(t); s.Persona != "architect" || s.Repos[0].Branch.Name != fmt.Sprintf("uniflow/thread-%d", thread.ID) {
		t.Fatalf("started %s on %+v", s.Persona, s.Repos[0].Branch)
	}
	got, _ := f.d.Threads.Get(f.ctx, thread.ID)
	if got.Lead != "architect" {
		t.Fatalf("lead %q", got.Lead)
	}
}

func TestAThreadLedByWhomThePersonChose(t *testing.T) {
	f := teamFixture(t)

	_, err := f.d.Threads.Open(f.ctx, threads.NewThread{ProjectID: f.project.ID, Text: "Review #12", By: "jan", Lead: "reviewer"})
	f.must(err)
	f.dispatch()

	if s := f.gw.lastStart(t); s.Persona != "reviewer" {
		t.Fatalf("started %s", s.Persona)
	}
}

func TestAMessageNamingAPersonaGoesToItAlone(t *testing.T) {
	f := teamFixture(t)
	thread := f.open("Build the login page")
	lead := f.gw.lastStart(t)
	f.started(lead.RunID)
	f.call(lead.RunID, protocol.ToolDelegate, protocol.DelegateArgs{To: "reviewer", Brief: "Review it"})
	f.dispatch()
	rev := f.gw.lastStart(t)
	f.must(f.d.Runs.RunStarted(f.ctx, "w1", protocol.RunStarted{RunID: rev.RunID}))

	_, err := f.d.Threads.Post(f.ctx, thread.ID, "reviewer: check the tests too", "jan", "")
	f.must(err)

	if d := f.gw.delivers[len(f.gw.delivers)-1]; d.RunID != rev.RunID {
		t.Fatalf("delivered to run %d, want the reviewer's %d", d.RunID, rev.RunID)
	}
	if res := f.call(lead.RunID, protocol.ToolReadMessages, protocol.ReadMessagesArgs{}); res.Text != "No new messages." {
		t.Fatalf("the lead read %q", res.Text)
	}
	if res := f.call(rev.RunID, protocol.ToolReadMessages, protocol.ReadMessagesArgs{}); !strings.Contains(res.Text, "check the tests too") {
		t.Fatalf("the reviewer read %q", res.Text)
	}
}

func TestOnlyTheLeadHandsWorkOut(t *testing.T) {
	f := teamFixture(t)
	f.open("Build the login page")
	lead := f.gw.lastStart(t)
	f.started(lead.RunID)
	f.call(lead.RunID, protocol.ToolDelegate, protocol.DelegateArgs{To: "reviewer", Brief: "Review it"})
	f.dispatch()
	rev := f.gw.lastStart(t)
	f.must(f.d.Runs.RunStarted(f.ctx, "w1", protocol.RunStarted{RunID: rev.RunID}))

	if why := f.callErr(rev.RunID, protocol.ToolDelegate, protocol.DelegateArgs{To: "architect", Brief: "Design it"}); !strings.Contains(why, "only the lead") {
		t.Fatalf("refused with %q", why)
	}
	if why := f.callErr(lead.RunID, protocol.ToolDelegate, protocol.DelegateArgs{To: "tester", Brief: "Test it"}); !strings.Contains(why, "not on the team") {
		t.Fatalf("refused with %q", why)
	}
	if why := f.callErr(rev.RunID, protocol.ToolSendMessage, protocol.SendMessageArgs{To: "architect", Text: "hi"}); !strings.Contains(why, "not at work") {
		t.Fatalf("refused with %q", why)
	}
	f.call(rev.RunID, protocol.ToolSendMessage, protocol.SendMessageArgs{To: "lead", Text: "Which branch?"})
	if d := f.gw.delivers[len(f.gw.delivers)-1]; d.RunID != lead.RunID {
		t.Fatalf("delivered to %d", d.RunID)
	}
}

func TestAPersonaWhoseSessionEndsTellsTheLeadNotTheThread(t *testing.T) {
	f := teamFixture(t)
	thread := f.open("Build the login page")
	lead := f.gw.lastStart(t)
	f.started(lead.RunID)
	f.call(lead.RunID, protocol.ToolDelegate, protocol.DelegateArgs{To: "reviewer", Brief: "Review it"})
	f.dispatch()
	rev := f.gw.lastStart(t)
	f.must(f.d.Runs.RunStarted(f.ctx, "w1", protocol.RunStarted{RunID: rev.RunID}))

	f.must(f.d.Runs.RunFinished(f.ctx, "w1", protocol.RunFinished{RunID: rev.RunID, Error: "exit status 4"}))

	f.expectState(thread.ID, threads.StateRunning)
	if res := f.call(lead.RunID, protocol.ToolReadMessages, protocol.ReadMessagesArgs{}); !strings.Contains(res.Text, "reviewer's session ended before it finished") {
		t.Fatalf("the lead read %q", res.Text)
	}
}

func TestAThreadWaitsWhileAnyPersonasQuestionIsOpen(t *testing.T) {
	f := teamFixture(t)
	thread := f.open("Build the login page")
	lead := f.gw.lastStart(t)
	f.started(lead.RunID)
	f.call(lead.RunID, protocol.ToolDelegate, protocol.DelegateArgs{To: "reviewer", Brief: "Review it"})
	f.dispatch()
	rev := f.gw.lastStart(t)
	f.must(f.d.Runs.RunStarted(f.ctx, "w1", protocol.RunStarted{RunID: rev.RunID}))
	f.call(lead.RunID, protocol.ToolAskHuman, protocol.AskHumanArgs{Question: "Dark mode?"})
	f.call(rev.RunID, protocol.ToolAskHuman, protocol.AskHumanArgs{Question: "Strict lint?"})

	_, err := f.d.Threads.Post(f.ctx, thread.ID, "reviewer: yes, strict", "jan", "")
	f.must(err)

	f.expectState(thread.ID, threads.StateWaitingHuman)
	if q := f.openQuestion(thread.ID); q.Text != "Dark mode?" {
		t.Fatalf("open question %q", q.Text)
	}
	_, err = f.d.Threads.Post(f.ctx, thread.ID, "No", "jan", "")
	f.must(err)
	f.expectState(thread.ID, threads.StateRunning)
}

func TestAProjectsOverviewSumsUpItsThreadsAndWhatTheirRunsUsed(t *testing.T) {
	f := teamFixture(t)
	f.open("Build the login page")
	lead := f.gw.lastStart(t)
	f.started(lead.RunID)
	f.must(f.d.Runs.RunUsage(f.ctx, "w1", protocol.RunUsage{RunID: lead.RunID, Usage: protocol.Usage{InputTokens: 10, OutputTokens: 5, Cost: 0.5, Currency: "USD"}}))
	f.call(lead.RunID, protocol.ToolDelegate, protocol.DelegateArgs{To: "reviewer", Brief: "Review it"})
	f.dispatch()
	rev := f.gw.lastStart(t)
	f.must(f.d.Runs.RunStarted(f.ctx, "w1", protocol.RunStarted{RunID: rev.RunID}))
	f.must(f.d.Runs.RunUsage(f.ctx, "w1", protocol.RunUsage{RunID: rev.RunID, Usage: protocol.Usage{InputTokens: 1, Cost: 0.25, Currency: "USD"}}))
	f.open("Fix the footer")

	o, err := f.d.Runs.ProjectOverview(f.ctx, f.project.ID)
	f.must(err)

	if o.Total.Threads != 2 || o.Threads[threads.StateRunning] != 1 || o.Runs != 3 || o.ActiveRuns != 3 || o.Total.Cost != 0.75 || o.Week.InputTokens != 11 {
		t.Fatalf("overview %+v", o)
	}
	if len(o.ByPersona) != 2 || o.ByPersona[0].Persona != "engineer" || o.ByPersona[0].Runs != 2 || o.ByPersona[1].Cost != 0.25 {
		t.Fatalf("by persona %+v", o.ByPersona)
	}
}

func TestAThreadsEventsSayWhoDidWhatToWhom(t *testing.T) {
	f := teamFixture(t)
	thread := f.open("Build the login page")
	lead := f.gw.lastStart(t)
	f.started(lead.RunID)
	f.call(lead.RunID, protocol.ToolDelegate, protocol.DelegateArgs{To: "reviewer", Brief: "Review it"})
	f.dispatch()
	rev := f.gw.lastStart(t)
	f.must(f.d.Runs.RunStarted(f.ctx, "w1", protocol.RunStarted{RunID: rev.RunID}))
	f.must(f.d.Runs.RunUsage(f.ctx, "w1", protocol.RunUsage{RunID: rev.RunID, Usage: protocol.Usage{Turns: 1, InputTokens: 7, Cost: 0.1}}))
	f.call(rev.RunID, protocol.ToolFinish, protocol.FinishArgs{Summary: "Looks good"})

	es, err := f.d.Threads.Events(f.ctx, thread.ID, 0)
	f.must(err)

	var got []string
	for _, e := range es {
		got = append(got, fmt.Sprintf("%s %s>%s", e.Kind, e.Actor, e.Target))
		if strings.Contains(string(e.Data), lead.JobToken) || strings.Contains(string(e.Data), rev.JobToken) {
			t.Fatalf("an event keeps a job token: %s", e.Data)
		}
	}
	want := []string{
		"thread.state jan>", "message jan>", "run.queued uniflow>engineer", "run.assigned engineer>", "run.started engineer>",
		"thread.state uniflow>", "message engineer>reviewer", "run.queued uniflow>reviewer", "tool engineer>reviewer",
		"run.assigned reviewer>", "run.started reviewer>", "turn reviewer>", "message reviewer>engineer", "run.ended reviewer>", "tool reviewer>",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("events:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if !strings.Contains(string(es[3].Data), "You lead this thread") {
		t.Fatalf("the assigned run keeps no prompt: %s", es[3].Data)
	}
}

func TestAPersonaToldOnlyWhoItIsStillGetsTheThread(t *testing.T) {
	f := teamFixture(t)
	p := config.DefaultPersona()
	p.Name, p.DisplayName = "architect", "Architect"
	_, err := f.d.Config.SavePersona(f.ctx, p)
	f.must(err)
	f.tell("architect", 0, "Role", "You are an architect, you only consult.")

	f.open("architect: sketch the API")

	s := f.gw.lastStart(t)
	for _, want := range []string{"You are an architect, you only consult.", "# What is asked\narchitect: sketch the API",
		"# The conversation so far\njan (human): architect: sketch the API", "job_token: " + s.JobToken, "# Your team"} {
		if !strings.Contains(s.Prompt, want) {
			t.Fatalf("the prompt lacks %q:\n%s", want, s.Prompt)
		}
	}
}
