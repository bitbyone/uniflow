//go:build integration

package postgres_test

import (
	"context"
	"slices"
	"testing"

	"github.com/bitbyone/uniflow/internal/server/core/blocks"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
)

func TestBlocksKeepTheirListsGroupsAndOverrides(t *testing.T) {
	ctx := context.Background()
	st := open(t, ctx)
	must(t, st.UpsertPersona(ctx, config.DefaultPersona()))
	p := projects.Project{Name: "a", Env: "dev", Persona: "engineer"}
	must(t, st.CreateProject(ctx, &p))
	text := func(name string) blocks.Block {
		b := blocks.Block{Kind: blocks.Text, Name: name, Text: name + "."}
		must(t, st.CreateBlock(ctx, &b))
		return b
	}
	one, two := text("one"), text("two")
	g := blocks.Block{Kind: blocks.Group, Name: "both", Heading: true, Library: true, Blocks: []int64{two.ID, one.ID}}
	must(t, st.CreateBlock(ctx, &g))
	here := blocks.Level{Persona: "engineer", ProjectID: p.ID}
	must(t, st.PutList(ctx, blocks.List{Blocks: []int64{g.ID}}))
	must(t, st.PutList(ctx, blocks.List{Level: here, Blocks: []int64{one.ID, two.ID}}))
	must(t, st.PutList(ctx, blocks.List{Level: here, Blocks: []int64{two.ID}}))
	must(t, st.PutOverride(ctx, blocks.Override{Level: here, BlockID: one.ID, Off: true}))
	must(t, st.PutOverride(ctx, blocks.Override{Level: here, BlockID: one.ID, Replacement: two.ID}))

	bs, err := st.ListBlocks(ctx)
	must(t, err)
	ls, err := st.ListLists(ctx)
	must(t, err)
	os, err := st.ListOverrides(ctx)
	must(t, err)
	if len(bs) != 3 || !slices.Equal(bs[2].Blocks, []int64{two.ID, one.ID}) || !bs[2].Heading || bs[0].Blocks != nil {
		t.Fatalf("blocks %+v", bs)
	}
	if len(ls) != 2 || ls[0].Level != (blocks.Level{}) || !slices.Equal(ls[1].Blocks, []int64{two.ID}) {
		t.Fatalf("lists %+v", ls)
	}
	if len(os) != 1 || os[0].Off || os[0].Replacement != two.ID {
		t.Fatalf("overrides %+v", os)
	}

	must(t, st.DeleteBlock(ctx, two.ID))
	bs, _ = st.ListBlocks(ctx)
	ls, _ = st.ListLists(ctx)
	os, _ = st.ListOverrides(ctx)
	if len(bs) != 2 || !slices.Equal(bs[1].Blocks, []int64{one.ID}) || len(ls) != 1 || len(os) != 0 {
		t.Fatalf("after a block is gone: %+v %+v %+v", bs, ls, os)
	}
	must(t, st.PutOverride(ctx, blocks.Override{Level: here, BlockID: one.ID, Off: true}))
	must(t, st.PutOverride(ctx, blocks.Override{Level: here, BlockID: one.ID}))
	if os, _ = st.ListOverrides(ctx); len(os) != 0 {
		t.Fatalf("an override taken back: %+v", os)
	}
}
