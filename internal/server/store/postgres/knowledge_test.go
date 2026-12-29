//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/bitbyone/uniflow/internal/server/core/blocks"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/knowledge"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/core/runs"
	"github.com/bitbyone/uniflow/internal/server/core/threads"
	"github.com/bitbyone/uniflow/internal/server/store/postgres"
)

func TestARunKeepsTheVersionItGot(t *testing.T) {
	ctx := context.Background()
	st := open(t, ctx)
	must(t, st.UpsertPersona(ctx, config.Persona{Name: "engineer", DisplayName: "Engineer", Agent: "claude"}))
	p := projects.Project{Name: "web", Env: "dev", Persona: "engineer"}
	must(t, st.CreateProject(ctx, &p))
	thread := threads.Thread{ProjectID: p.ID, Title: "x", State: threads.StateDone, Lead: "engineer"}
	must(t, st.CreateThread(ctx, &thread))
	run := runs.Run{ThreadID: thread.ID, Persona: "engineer", Agent: "claude", Env: "dev", State: runs.StateQueued}
	must(t, st.CreateRun(ctx, &run))
	src := knowledge.Source{Kind: knowledge.Doc, ProjectID: p.ID, URL: "https://x/y", Name: "y", Description: "why", Commit: "c1", CheckedAt: time.Now(), Skipped: []string{"a: b"}}
	must(t, st.CreateSource(ctx, &src))
	again := src
	if err := st.CreateSource(ctx, &again); !errors.Is(err, core.ErrConflict) {
		t.Fatalf("the same source twice: %v", err)
	}
	item := knowledge.Item{Kind: knowledge.Doc, SourceID: src.ID, Path: "a.md"}
	must(t, st.CreateItem(ctx, &item))
	version := func(text string) knowledge.Item {
		must(t, st.PutVersion(ctx, item.ID, "c1", knowledge.Content{Path: "a.md", Name: "a.md", Description: text, Links: []string{"b.md"},
			Files: []knowledge.File{{Path: "a.md", Data: []byte(text)}, {Path: "b.sh", Executable: true}}}))
		i, err := st.GetItem(ctx, item.ID)
		must(t, err)
		return i
	}

	if s, err := st.GetSource(ctx, src.ID); err != nil || s.Name != "y" || s.Description != "why" {
		t.Fatalf("source %+v, %v", s, err)
	}
	unseen := version("one")
	got := version("two")
	must(t, st.PutGiven(ctx, run.ID, []knowledge.Given{{VersionID: unseen.VersionID + 1, Path: "k/a.md"}}))
	latest := version("three")

	if got.ProjectID != p.ID || got.Description != "two" || got.Size != 3 || len(got.Links) != 1 || latest.Hash == got.Hash {
		t.Fatalf("item %+v, then %+v", got, latest)
	}
	if fs, _ := st.Files(ctx, unseen.VersionID); len(fs) != 0 {
		t.Fatalf("a version no run got stays: %+v", fs)
	}
	must(t, st.DeleteSource(ctx, src.ID))
	given, err := st.ListGiven(ctx, run.ID)
	must(t, err)
	if len(given) != 1 || given[0].Description != "two" || given[0].Kind != knowledge.Doc {
		t.Fatalf("given %+v", given)
	}
	fs, err := st.Files(ctx, given[0].VersionID)
	must(t, err)
	if len(fs) != 2 || string(fs[0].Data) != "two" || !fs[1].Executable {
		t.Fatalf("files %+v", fs)
	}
	var left int
	must(t, postgres.Raw(st, ctx, `SELECT count(*) FROM knowledge_versions`, &left))
	if left != 1 {
		t.Fatalf("%d versions are left", left)
	}
}

func TestABlockOfAnItemThatIsGoneIsGone(t *testing.T) {
	ctx := context.Background()
	st := open(t, ctx)
	must(t, st.UpsertPersona(ctx, config.Persona{Name: "engineer", DisplayName: "Engineer", Agent: "claude"}))
	item := knowledge.Item{Kind: knowledge.Doc}
	must(t, st.CreateItem(ctx, &item))
	b := blocks.Block{Kind: blocks.Doc, ItemID: item.ID}
	must(t, st.CreateBlock(ctx, &b))
	must(t, st.PutList(ctx, blocks.List{Level: blocks.Level{Persona: "engineer"}, Blocks: []int64{b.ID}}))

	must(t, st.DeleteItem(ctx, item.ID))

	bs, err := st.ListBlocks(ctx)
	must(t, err)
	ls, err := st.ListLists(ctx)
	must(t, err)
	if len(bs) != 0 || len(ls) != 0 {
		t.Fatalf("blocks %+v, lists %+v", bs, ls)
	}
}
