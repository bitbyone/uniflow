package app_test

import (
	"github.com/bitbyone/uniflow/internal/server/core/blocks"
	"github.com/bitbyone/uniflow/internal/server/core/knowledge"
	"github.com/bitbyone/uniflow/internal/server/core/mcps"
)

// place puts a new block at the end of a level's list, defined where the
// list is.
func (f *fixture) place(persona string, project int64, b blocks.Block) (blocks.Block, error) {
	f.t.Helper()
	at := blocks.Level{Persona: persona, ProjectID: project}
	l, err := f.d.Blocks.Layout(f.ctx)
	f.must(err)
	list := []int64{}
	for _, x := range l.Lists {
		if x.Level == at {
			list = x.Blocks
		}
	}
	b.ID, b.ProjectID = -1, project
	made, err := f.d.Blocks.Apply(f.ctx, blocks.Change{Blocks: []blocks.Block{b}, Lists: []blocks.List{{Level: at, Blocks: append(list, -1)}}})
	b.ID = made[-1]
	return b, err
}

func (f *fixture) tell(persona string, project int64, name, text string) blocks.Block {
	f.t.Helper()
	b, err := f.place(persona, project, blocks.Block{Kind: blocks.Text, Name: name, Text: text})
	f.must(err)
	return b
}

func (f *fixture) give(i knowledge.Item, persona string, project int64, always bool) {
	f.t.Helper()
	_, err := f.place(persona, project, blocks.Block{Kind: blocks.Kind(i.Kind), ItemID: i.ID, Always: always})
	f.must(err)
}

func (f *fixture) assign(srv mcps.Server, persona string, project int64) {
	f.t.Helper()
	f.must(f.assignTools(srv, persona, project, nil))
}

func (f *fixture) assignTools(srv mcps.Server, persona string, project int64, tools []string) error {
	f.t.Helper()
	_, err := f.place(persona, project, blocks.Block{Kind: blocks.MCP, ServerID: srv.ID, Tools: tools})
	return err
}
