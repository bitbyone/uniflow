package app_test

import (
	"testing"

	"github.com/bitbyone/uniflow/internal/protocol"
)

func TestAnOverviewSaysWhatGoesOnAndWhatWaitsForAPerson(t *testing.T) {
	f := newFixture(t)
	f.worker("w1", 2)
	asks := f.open("Pick a database")
	asking := f.gw.lastStart(t)
	f.started(asking.RunID)
	works := f.open("Write the docs")
	f.started(f.gw.lastStart(t).RunID)
	f.call(asking.RunID, protocol.ToolAskHuman, protocol.AskHumanArgs{Question: "Which one?"})

	o, err := f.d.Runs.ProjectOverview(f.ctx, f.project.ID)
	f.must(err)
	if len(o.Now) != 2 || o.Now[0].ThreadID != asks.ID || !o.Now[0].Question || o.Now[0].Text != "Which one?" || o.Now[0].Persona == "" {
		t.Fatalf("a question comes first: %+v", o.Now)
	}
	if o.Now[1].ThreadID != works.ID || o.Now[1].Question || o.Now[1].Text != works.Title {
		t.Fatalf("then who works: %+v", o.Now[1])
	}
	if len(o.Days) != 14 || o.Days[13].Threads != 2 || o.Days[12].Threads != 0 {
		t.Fatalf("the threads by day: %+v", o.Days)
	}
	if o.Latest == nil {
		t.Fatal("no latest thread")
	}

	f.must(f.d.Threads.Answer(f.ctx, f.openQuestion(asks.ID).ID, "Postgres", "jan"))
	o, err = f.d.Runs.ProjectOverview(f.ctx, f.project.ID)
	f.must(err)
	if len(o.Now) != 2 || o.Now[0].Question || o.Now[1].Question {
		t.Fatalf("answered, both work: %+v", o.Now)
	}
}
