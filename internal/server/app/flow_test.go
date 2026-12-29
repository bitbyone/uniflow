package app_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/core/threads"
)

// flowFixture is the team project with a flow, run by default unless
// named otherwise.
func flowFixture(t *testing.T, source string, byDefault bool) *fixture {
	f := teamFixture(t)
	f.project.Flows = []projects.Flow{{Source: source}}
	if byDefault {
		def, errs := projects.ParseFlow(source, f.project)
		if len(errs) > 0 {
			t.Fatal(errs)
		}
		f.project.DefaultFlow = def.Name
	}
	p, err := f.d.Projects.Save(f.ctx, f.project)
	f.must(err)
	f.project = p
	return f
}

// step starts the run the flow just queued, and checks whose it is.
func (f *fixture) step(persona string) protocol.RunSpec {
	f.t.Helper()
	f.dispatch()
	s := f.gw.lastStart(f.t)
	if s.Persona != persona {
		f.t.Fatalf("the flow started %s, want %s", s.Persona, persona)
	}
	f.must(f.d.Runs.RunStarted(f.ctx, "w1", protocol.RunStarted{RunID: s.RunID}))
	return s
}

func TestADefaultFlowGoesStepByStepUntilTheReviewApproves(t *testing.T) {
	f := flowFixture(t, projects.ExampleFlow, true)
	thread, err := f.d.Threads.Open(f.ctx, threads.NewThread{ProjectID: f.project.ID, Text: "Build the login page", By: "jan"})
	f.must(err)

	build := f.step("engineer")
	branch := fmt.Sprintf("uniflow/thread-%d", thread.ID)
	if !strings.Contains(build.Prompt, "You do its step build, on the thread's branch, "+branch) || strings.Contains(build.Prompt, "# Your team") {
		t.Fatalf("build's prompt:\n%s", build.Prompt)
	}
	if why := f.callErr(build.RunID, protocol.ToolDelegate, protocol.DelegateArgs{To: "reviewer", Brief: "review"}); !strings.Contains(why, "not free") {
		t.Fatalf("a step that is not free delegated: %s", why)
	}
	f.call(build.RunID, protocol.ToolFinish, protocol.FinishArgs{Summary: "PR #1"})

	review := f.step("reviewer")
	if review.Repos[0].Branch.Name != branch {
		t.Fatalf("the review works on %s", review.Repos[0].Branch.Name)
	}
	if why := f.callErr(review.RunID, protocol.ToolFinish, protocol.FinishArgs{Summary: "?"}); !strings.Contains(why, "approved, changes") {
		t.Fatalf("finished without an outcome: %s", why)
	}
	f.call(review.RunID, protocol.ToolFinish, protocol.FinishArgs{Summary: "Name the button", Outcome: "changes"})

	again := f.step("engineer")
	if !strings.Contains(again.Prompt, "round 2") || !strings.Contains(again.Prompt, "The reviewer asked for changes: Name the button") {
		t.Fatalf("the second build's prompt:\n%s", again.Prompt)
	}
	f.call(again.RunID, protocol.ToolFinish, protocol.FinishArgs{Summary: "PR #1, the button named"})
	review = f.step("reviewer")
	f.call(review.RunID, protocol.ToolFinish, protocol.FinishArgs{Summary: "Approved", Outcome: "approved"})

	f.expectState(thread.ID, threads.StateDone)
	fr, _, err := f.d.Threads.FlowRun(f.ctx, thread.ID)
	f.must(err)
	if fr.Ended != "done" || fr.Visits["build"] != 2 || fr.Outputs["review"].Outcome != "approved" {
		t.Fatalf("flow run %+v", fr)
	}
}

func TestAStepThatRanItsRoundsAsksThePersonHowToGoOn(t *testing.T) {
	f := flowFixture(t, strings.Replace(projects.ExampleFlow, "max_visits: 3", "max_visits: 1", 1), true)
	thread, err := f.d.Threads.Open(f.ctx, threads.NewThread{ProjectID: f.project.ID, Text: "Build it", By: "jan"})
	f.must(err)
	f.call(f.step("engineer").RunID, protocol.ToolFinish, protocol.FinishArgs{Summary: "built"})
	f.call(f.step("reviewer").RunID, protocol.ToolFinish, protocol.FinishArgs{Summary: "redo", Outcome: "changes"})
	f.call(f.step("engineer").RunID, protocol.ToolFinish, protocol.FinishArgs{Summary: "rebuilt"})

	f.expectState(thread.ID, threads.StateWaitingHuman)
	q := f.openQuestion(thread.ID)
	if !strings.Contains(q.Text, "Step review of flow build-review ran 1 times") || len(q.Options) != 3 {
		t.Fatalf("question %+v", q)
	}
	f.must(f.d.Threads.Answer(f.ctx, q.ID, "One more round", "jan"))

	f.call(f.step("reviewer").RunID, protocol.ToolFinish, protocol.FinishArgs{Summary: "fine", Outcome: "approved"})
	f.expectState(thread.ID, threads.StateDone)
}

func TestAPersonsStepAsksAndTheFlowGoesByTheAnswer(t *testing.T) {
	f := flowFixture(t, `name: gated
start: go
steps:
  go:
    ask: Start the work?
    options: [yes, no]
    on: {yes: build, no: fail}
  build:
    persona: architect
    do: Sketch it.
    model: opus
`, true)
	thread, err := f.d.Threads.Open(f.ctx, threads.NewThread{ProjectID: f.project.ID, Text: "A thing", By: "jan"})
	f.must(err)
	f.dispatch()
	if len(f.gw.starts) != 0 {
		t.Fatalf("a run started before the person answered: %+v", f.gw.starts)
	}
	f.expectState(thread.ID, threads.StateWaitingHuman)

	_, err = f.d.Threads.Post(f.ctx, thread.ID, "yes", "jan", "")
	f.must(err)

	if s := f.step("architect"); s.Model != "opus" {
		t.Fatalf("the step's model is %q", s.Model)
	}
}

func TestAFlowNamedInTheMessageRunsAndANamedPersonRunsNone(t *testing.T) {
	f := flowFixture(t, projects.ExampleFlow, false)

	f.open("flow:build-review Build the login page")
	if s := f.gw.lastStart(t); s.Persona != "engineer" || !strings.Contains(s.Prompt, "step build") {
		t.Fatalf("started %s:\n%s", s.Persona, s.Prompt)
	}

	f.open("architect: sketch the API")
	if s := f.gw.lastStart(t); s.Persona != "architect" || strings.Contains(s.Prompt, "# Your step") {
		t.Fatalf("started %s:\n%s", s.Persona, s.Prompt)
	}
}

func TestAFreeStepIsLedByItsPersonaWhoHandsWorkOut(t *testing.T) {
	f := flowFixture(t, `name: free-then-review
start: lead
steps:
  lead:
    persona: architect
    free: true
    do: Plan it and have the team build it.
    next: review
  review:
    persona: reviewer
    do: Review it.
`, true)
	thread, err := f.d.Threads.Open(f.ctx, threads.NewThread{ProjectID: f.project.ID, Text: "Build it", By: "jan"})
	f.must(err)
	lead := f.step("architect")
	if !strings.Contains(lead.Prompt, "You lead this thread") || !strings.Contains(lead.Prompt, "step lead") {
		t.Fatalf("the free step's prompt:\n%s", lead.Prompt)
	}
	f.call(lead.RunID, protocol.ToolDelegate, protocol.DelegateArgs{To: "engineer", Brief: "Build the API"})
	eng := f.step("engineer")
	if b := eng.Repos[0].Branch; b.Name != fmt.Sprintf("uniflow/thread-%d-engineer", thread.ID) {
		t.Fatalf("the engineer works on %+v", b)
	}
	f.call(eng.RunID, protocol.ToolFinish, protocol.FinishArgs{Summary: "API built"})
	f.call(lead.RunID, protocol.ToolReadMessages, protocol.ReadMessagesArgs{})
	f.call(lead.RunID, protocol.ToolFinish, protocol.FinishArgs{Summary: "Planned and built"})

	f.call(f.step("reviewer").RunID, protocol.ToolFinish, protocol.FinishArgs{Summary: "Good"})
	f.expectState(thread.ID, threads.StateDone)
}
