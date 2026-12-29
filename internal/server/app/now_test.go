package app_test

import (
	"slices"
	"testing"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core/runs"
)

func (f *fixture) now() runs.Now {
	f.t.Helper()
	n, err := f.d.Runs.Now(f.ctx)
	f.must(err)
	return n
}

func TestAStartIsToldStepByStepAndNeverGoesBack(t *testing.T) {
	f := newFixture(t)
	f.worker("w1", 1)
	thread := f.open("Write the docs")
	run := f.gw.lastStart(t).RunID
	if a := f.now().Agents; len(a) != 1 || a[0].State != runs.StateAssigned || a[0].Step != "" || a[0].Waits != nil {
		t.Fatalf("given to a worker: %+v", a)
	}

	f.must(f.d.Runs.RunStarted(f.ctx, "w1", protocol.RunStarted{RunID: run, Step: protocol.StepSandbox}))
	if a := f.now().Agents[0]; a.Step != protocol.StepSandbox || a.ThreadID != thread.ID || a.Title != thread.Title {
		t.Fatalf("started: %+v", a)
	}
	for _, step := range []string{protocol.StepAgent, protocol.StepCode, "unheard of"} {
		f.must(f.d.Runs.RunStep(f.ctx, "w1", protocol.RunStep{RunID: run, Step: step}))
	}
	if a := f.now().Agents[0]; a.Step != protocol.StepAgent || a.Usually != nil {
		t.Fatalf("the furthest step stands: %+v", a)
	}
	f.call(run, protocol.ToolUpdateStatus, protocol.UpdateStatusArgs{Text: "Reading"})
	if a := f.now().Agents[0]; a.Text != "Reading" {
		t.Fatalf("what the agent says: %+v", a)
	}
}

func TestAStepSaysUntilWhenItUsuallyTakesOnceEarlierStartsDo(t *testing.T) {
	f := newFixture(t)
	f.worker("w1", 1)
	for range 6 {
		f.open("Write the docs")
		run := f.gw.lastStart(t).RunID
		f.must(f.d.Runs.RunStarted(f.ctx, "w1", protocol.RunStarted{RunID: run, Step: protocol.StepSandbox}))
		f.must(f.d.Runs.RunStep(f.ctx, "w1", protocol.RunStep{RunID: run, Step: protocol.StepWork}))
		f.call(run, protocol.ToolFinish, protocol.FinishArgs{Summary: "done"})
	}
	f.open("Write the docs")
	f.must(f.d.Runs.RunStarted(f.ctx, "w1", protocol.RunStarted{RunID: f.gw.lastStart(t).RunID, Step: protocol.StepSandbox}))

	if a := f.now().Agents[0]; a.Usually == nil || !a.Usually.After(a.Since) {
		t.Fatalf("no time it usually takes: %+v", a)
	}
}

func TestAQueuedRunSaysWhatItWaitsFor(t *testing.T) {
	f := newFixture(t)
	waits := func() runs.Waits {
		t.Helper()
		i := slices.IndexFunc(f.now().Agents, func(a runs.AtWork) bool { return a.State == runs.StateQueued })
		if i < 0 || f.now().Agents[i].Waits == nil {
			t.Fatalf("nothing waits: %+v", f.now().Agents)
		}
		return *f.now().Agents[i].Waits
	}
	first := f.open("first")
	if w := waits(); w.For != runs.ForSetup {
		t.Fatalf("no worker at all: %+v", w)
	}

	f.worker("w1", 1)
	f.dispatch()
	run := f.gw.lastStart(t).RunID
	f.started(run)
	f.open("second")
	if w := waits(); w.For != runs.ForSlot || !slices.Equal(w.Workers, []string{"w1"}) || len(w.Askers) != 0 {
		t.Fatalf("a full worker: %+v", w)
	}

	f.call(run, protocol.ToolAskHuman, protocol.AskHumanArgs{Question: "Which?", Options: []string{"A"}})
	if w := waits(); !slices.Equal(w.Askers, []string{f.project.Persona}) {
		t.Fatalf("the slot is held by who waits for an answer: %+v", w)
	}
	n := f.now()
	if len(n.Asks) != 1 || n.Asks[0].ThreadID != first.ID || n.Asks[0].Persona != f.project.Persona || len(n.Asks[0].Question.Options) != 1 || len(n.Agents) != 1 {
		t.Fatalf("who asks is not at work: %+v", n)
	}

	f.must(f.d.Runs.WorkerGone(f.ctx, "w1"))
	if w := waits(); w.For != runs.ForWorker || !slices.Equal(w.Workers, []string{"w1"}) {
		t.Fatalf("an offline worker: %+v", w)
	}
}

func TestAnAgentWhoseWorkerDroppedOutIsLost(t *testing.T) {
	f := newFixture(t)
	f.worker("w1", 1)
	f.open("Write the docs")
	f.started(f.gw.lastStart(t).RunID)
	if f.now().Agents[0].Lost {
		t.Fatal("lost while its worker is online")
	}
	f.must(f.d.Runs.WorkerGone(f.ctx, "w1"))
	if a := f.now().Agents[0]; !a.Lost || a.Since.IsZero() {
		t.Fatalf("not lost: %+v", a)
	}
}

func TestWhatEndedIsToldTheLatestFirst(t *testing.T) {
	f := newFixture(t)
	f.worker("w1", 1)
	f.open("first")
	run := f.gw.lastStart(t).RunID
	f.started(run)
	f.call(run, protocol.ToolFinish, protocol.FinishArgs{Summary: "Wrote it."})
	second := f.open("second")
	run = f.gw.lastStart(t).RunID
	f.started(run)
	f.must(f.d.Runs.RunFinished(f.ctx, "w1", protocol.RunFinished{RunID: run, Error: "boom"}))

	e := f.now().Ended
	if len(e) != 2 || e[0].ThreadID != second.ID || e[0].State != runs.StateFailed || e[1].Text != "Wrote it." {
		t.Fatalf("ended %+v", e)
	}
}
