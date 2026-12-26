package app_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/blocks"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/core/runs"
)

// told is the texts of a preview's blocks, in order.
func told(p runs.Preview) string {
	var out []string
	for _, part := range p.Parts {
		if part.Kind == runs.PartBlock {
			out = append(out, strings.TrimSpace(part.Text))
		}
	}
	return strings.Join(out, " | ")
}

func TestAPersonaGetsTheCompanyItselfAndTheProjectInThatOrder(t *testing.T) {
	f := newFixture(t)
	me := config.DefaultPersona().Name
	f.tell("", f.project.ID, "About", "About demo.")
	f.tell(me, f.project.ID, "Only here", "Engineer in demo.")
	f.tell("", 0, "Culture", "How we work.")

	if got := told(f.preview(me)); got != "How we work. | "+config.DefaultRole+" | About demo. | Engineer in demo." {
		t.Fatalf("told %q", got)
	}
	other, err := f.d.Projects.Save(f.ctx, projects.Project{Name: "other", Env: "dev", Persona: me})
	f.must(err)
	p, err := f.d.Runs.Preview(f.ctx, other.ID, me)
	f.must(err)
	if got := told(p); got != "How we work. | "+config.DefaultRole {
		t.Fatalf("another project is told %q", got)
	}
}

func TestAChangedBlockReachesEveryoneWhoHasIt(t *testing.T) {
	f := newFixture(t)
	me := config.DefaultPersona().Name
	b := f.tell("", 0, "Culture", "Be brief.")
	b.Text = "Be very brief."

	_, err := f.d.Blocks.Apply(f.ctx, blocks.Change{Blocks: []blocks.Block{b}})
	f.must(err)

	if got := told(f.preview(me)); !strings.HasPrefix(got, "Be very brief.") {
		t.Fatalf("told %q", got)
	}
	reach, err := f.d.Blocks.Reach(f.ctx, b.ID)
	f.must(err)
	if len(reach) != 1 || reach[0].Persona != me || reach[0].ProjectID != f.project.ID {
		t.Fatalf("reach %+v", reach)
	}
}

func TestAGroupGivesItsBlocksInOrderUnderItsName(t *testing.T) {
	f := newFixture(t)
	me := config.DefaultPersona().Name
	made, err := f.d.Blocks.Apply(f.ctx, blocks.Change{
		Blocks: []blocks.Block{
			{ID: -1, Kind: blocks.Text, Name: "Brief", Text: "Be brief."},
			{ID: -2, Kind: blocks.Text, Name: "Honest", Text: "Say what you saw."},
			{ID: -3, Kind: blocks.Group, Name: "Culture", Heading: true, Library: true, Blocks: []int64{-2, -1}},
		},
		Lists: []blocks.List{{Blocks: []int64{-3}}},
	})
	f.must(err)

	if got := told(f.preview(me)); !strings.HasPrefix(got, "# Culture | Say what you saw. | Be brief.") {
		t.Fatalf("told %q", got)
	}

	// Placed twice, it is given once, where it comes first.
	f.must(f.applyErr(blocks.Change{Lists: []blocks.List{{Level: blocks.Level{Persona: me}, Blocks: []int64{made[-1]}}}}))
	if got := told(f.preview(me)); got != "# Culture | Say what you saw. | Be brief." {
		t.Fatalf("told %q", got)
	}
}

func TestAGroupNeverHoldsItself(t *testing.T) {
	f := newFixture(t)
	made, err := f.d.Blocks.Apply(f.ctx, blocks.Change{
		Blocks: []blocks.Block{
			{ID: -1, Kind: blocks.Group, Name: "Outer", Library: true},
			{ID: -2, Kind: blocks.Group, Name: "Inner", Library: true, Blocks: []int64{-1}},
		},
	})
	f.must(err)

	err = f.applyErr(blocks.Change{Blocks: []blocks.Block{{ID: made[-1], Kind: blocks.Group, Name: "Outer", Library: true, Blocks: []int64{made[-2]}}}})
	if !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("a circle: %v", err)
	}
}

func TestALevelTurnsOffOrReplacesWhatItInherits(t *testing.T) {
	f := newFixture(t)
	me := config.DefaultPersona().Name
	f.savePersona(config.Persona{Name: "reviewer", Agent: "claude"})
	f.project.Team = []string{"reviewer"}
	var err error
	f.project, err = f.d.Projects.Save(f.ctx, f.project)
	f.must(err)
	culture := f.tell("", 0, "Culture", "Be brief.")
	tests := f.tell("", 0, "Tests", "Write tests.")
	here := blocks.Level{Persona: me, ProjectID: f.project.ID}

	f.must(f.applyErr(blocks.Change{
		Blocks:    []blocks.Block{{ID: -1, Kind: blocks.Text, ProjectID: f.project.ID, Name: "Culture", Text: "Be thorough."}},
		Overrides: []blocks.Override{{Level: here, BlockID: culture.ID, Replacement: -1}, {Level: here, BlockID: tests.ID, Off: true}},
	}))

	if got := told(f.preview(me)); got != "Be thorough. | "+config.DefaultRole {
		t.Fatalf("the engineer is told %q", got)
	}
	if got := told(f.preview("reviewer")); got != "Be brief. | Write tests." {
		t.Fatalf("the reviewer is told %q", got)
	}

	// Taken back, it is as inherited, and the replacement nobody uses is gone.
	f.must(f.applyErr(blocks.Change{Overrides: []blocks.Override{{Level: here, BlockID: culture.ID}}}))
	if got := told(f.preview(me)); got != "Be brief. | "+config.DefaultRole {
		t.Fatalf("told %q", got)
	}
	l, err := f.d.Blocks.Layout(f.ctx)
	f.must(err)
	if len(l.Blocks) != 3 {
		t.Fatalf("blocks %+v", l.Blocks)
	}
}

func TestACompanyBlockUsesNothingOfAProject(t *testing.T) {
	f := newFixture(t)
	own := f.tell("", f.project.ID, "About", "About demo.")

	for _, ch := range []blocks.Change{
		{Lists: []blocks.List{{Blocks: []int64{own.ID}}}},
		{Blocks: []blocks.Block{{ID: -1, Kind: blocks.Group, Name: "All", Library: true, Blocks: []int64{own.ID}}}},
		{Blocks: []blocks.Block{{ID: -1, Kind: blocks.Text, Name: ""}}, Lists: []blocks.List{{Blocks: []int64{-1}}}},
	} {
		if err := f.applyErr(ch); !errors.Is(err, core.ErrInvalid) {
			t.Errorf("%+v: %v", ch, err)
		}
	}
}

func TestABlockOutOfTheLibraryIsGoneOnceNothingUsesIt(t *testing.T) {
	f := newFixture(t)
	kept := f.tell("", 0, "Kept", "Kept.")
	gone := f.tell("", 0, "Gone", "Gone.")
	kept.Library = true
	f.must(f.applyErr(blocks.Change{Blocks: []blocks.Block{kept}, Lists: []blocks.List{{}}}))

	l, err := f.d.Blocks.Layout(f.ctx)
	f.must(err)
	for _, b := range l.Blocks {
		if b.ID == gone.ID {
			t.Fatalf("still there: %+v", b)
		}
	}
	if _, ok := find(l.Blocks, kept.ID); !ok {
		t.Fatal("the library's block is gone")
	}
}

func find(bs []blocks.Block, id int64) (blocks.Block, bool) {
	for _, b := range bs {
		if b.ID == id {
			return b, true
		}
	}
	return blocks.Block{}, false
}

func (f *fixture) applyErr(ch blocks.Change) error {
	_, err := f.d.Blocks.Apply(f.ctx, ch)
	return err
}
