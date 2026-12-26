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
	if len(o.Now) != 2 || o.Now[0].TaskID != asks.ID || !o.Now[0].Question || o.Now[0].Text != "Which one?" || o.Now[0].Persona == "" {
		t.Fatalf("a question comes first: %+v", o.Now)
	}
	if o.Now[1].TaskID != works.ID || o.Now[1].Question || o.Now[1].Text != works.Title {
		t.Fatalf("then who works: %+v", o.Now[1])
	}
	if len(o.Days) != 14 || o.Days[13].Tasks != 2 || o.Days[12].Tasks != 0 {
		t.Fatalf("the tasks by day: %+v", o.Days)
	}
	if o.Latest == nil {
		t.Fatal("no latest task")
	}

	f.must(f.d.Tasks.Answer(f.ctx, f.openQuestion(asks.ID).ID, "Postgres", "jan"))
	o, err = f.d.Runs.ProjectOverview(f.ctx, f.project.ID)
	f.must(err)
	if len(o.Now) != 2 || o.Now[0].Question || o.Now[1].Question {
		t.Fatalf("answered, both work: %+v", o.Now)
	}
}
