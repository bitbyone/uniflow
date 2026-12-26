package app_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/blocks"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/knowledge"
	"github.com/bitbyone/uniflow/internal/server/core/runs"
)

// wiki is one repository, and two of its folders as sources.
func (f *fixture) wiki() (api, security knowledge.Source) {
	f.t.Helper()
	f.repos.commit("main", map[string]string{
		"docs/api/README.md":       "# The API",
		"docs/api/login.md":        "# Login\nSee [tokens](../security/tokens.md), [errors](errors.md) and [no](gone.md).",
		"docs/api/errors.md":       "# Errors",
		"docs/security/tokens.md":  "# Tokens",
		"docs/security/private.md": "# Private",
	})
	var err error
	api, err = f.d.Knowledge.AddSource(f.ctx, knowledge.Source{Kind: knowledge.Doc, URL: skillsRepo, Dir: "docs/api", Name: "api-docs", Description: "How the API works"})
	f.must(err)
	security, err = f.d.Knowledge.AddSource(f.ctx, knowledge.Source{Kind: knowledge.Doc, URL: skillsRepo, Dir: "docs/security"})
	f.must(err)
	return api, security
}

func (f *fixture) placeAll(at blocks.Level, b blocks.Block) blocks.Block {
	f.t.Helper()
	b, err := f.place(at.Persona, at.ProjectID, b)
	f.must(err)
	return b
}

func links(p runs.Preview) string {
	out := []string{}
	for _, l := range p.Links {
		s := l.From + " > " + l.Text
		if l.Gone {
			s += " gone"
		}
		out = append(out, s)
	}
	return strings.Join(out, ", ")
}

func TestAMentionBecomesWhereTheThingIsOnceItIsGiven(t *testing.T) {
	f := newFixture(t)
	me := config.DefaultPersona().Name
	api, security := f.wiki()
	skill := f.write(knowledge.Skill, 0, "", skillText("code-review", "Reviews"))
	says := f.tell(me, 0, "API", "Read @api-docs/login.md first, all is in @api-docs. End with @code-review, not @param.")

	p := f.preview(me)
	if got := links(p); got != " > @api-docs/login.md,  > @api-docs,  > @code-review" {
		t.Fatalf("links %s", got)
	}
	if l := p.Links[0]; l.Block != says.ID || l.SourceID != api.ID || l.ItemID == 0 || l.Folder != "api-docs" {
		t.Fatalf("link %+v", l)
	}
	if !strings.Contains(told(p), "Read api-docs/login.md (not available) first") || !strings.Contains(told(p), "not @param.") {
		t.Fatalf("told %s", told(p))
	}

	here := blocks.Level{Persona: me, ProjectID: f.project.ID}
	f.give(skill, me, 0)
	f.placeAll(here, blocks.Block{Kind: blocks.Doc, SourceID: api.ID})

	p = f.preview(me)
	if got := links(p); got != "login.md > docs/security/tokens.md, login.md > docs/api/gone.md gone" {
		t.Fatalf("links %s", got)
	}
	want := "Read uniflow-knowledge/skills/docs/api/login.md first, all is in uniflow-knowledge/skills/docs/api. End with code-review, not @param."
	if !strings.Contains(told(p), want) {
		t.Fatalf("told %s", told(p))
	}
	line := "- `uniflow-knowledge/skills/docs/api/` - How the API works (3 documents, start with README.md)"
	docs := 0
	for _, part := range p.Parts {
		if part.Kind == runs.PartDocs {
			docs = strings.Count(part.Text, "\n- ")
			if !strings.Contains(part.Text, line) {
				t.Fatalf("documents %s", part.Text)
			}
		}
	}
	if docs != 1 {
		t.Fatalf("%d lines of documents", docs)
	}

	// One document of the other folder is where the link leads.
	tokens := p.Links[0].ItemID
	if tokens == 0 || p.Links[0].SourceID != security.ID {
		t.Fatalf("link %+v", p.Links[0])
	}
	f.placeAll(here, blocks.Block{Kind: blocks.Doc, ItemID: tokens})
	if got := links(f.preview(me)); got != "login.md > docs/api/gone.md gone" {
		t.Fatalf("links %s", got)
	}
}

func TestDocumentsWrittenInUniflowMentionOthers(t *testing.T) {
	f := newFixture(t)
	me := config.DefaultPersona().Name
	run := f.write(knowledge.Doc, f.project.ID, "run.md", "First @rules, then go.")
	rules := f.write(knowledge.Doc, 0, "rules.md", "# Rules")
	f.give(run, "", f.project.ID)
	if got := links(f.preview(me)); got != "run.md > @rules" {
		t.Fatalf("links %s", got)
	}
	f.give(rules, me, 0)
	f.worker("w1", 1)
	f.open("Do it")

	files, err := f.d.Runs.Files(f.ctx, "w1", f.gw.lastStart(t).RunID)
	f.must(err)

	got := ""
	for _, file := range files {
		got += string(file.Data) + "\n"
	}
	if !strings.Contains(got, "First uniflow-knowledge/rules.md, then go.") {
		t.Fatalf("files %s", got)
	}
}

func TestARenamedFolderIsStillMentioned(t *testing.T) {
	f := newFixture(t)
	me := config.DefaultPersona().Name
	api, security := f.wiki()
	b := f.tell(me, 0, "API", "Read @api-docs/login.md.")
	doc := f.write(knowledge.Doc, 0, "start.md", "All is in @api-docs.")

	f.must(f.d.Knowledge.Describe(f.ctx, api.ID, "http", "The API"))

	l, err := f.d.Blocks.Layout(f.ctx)
	f.must(err)
	if got, _ := find(l.Blocks, b.ID); got.Text != "Read @http/login.md." {
		t.Fatalf("text %q", got.Text)
	}
	_, files, err := f.d.Knowledge.Item(f.ctx, doc.ID)
	f.must(err)
	if string(files[0].Data) != "All is in @http." {
		t.Fatalf("document %q", files[0].Data)
	}
	if security.Name != "security" {
		t.Fatalf("a folder's name of its own %q", security.Name)
	}
	if err := f.d.Knowledge.Describe(f.ctx, security.ID, "http", ""); !errors.Is(err, core.ErrConflict) {
		t.Fatalf("two of one name: %v", err)
	}
}

func TestAProjectsBlockBecomesTheCompanysWithWhatItNeeds(t *testing.T) {
	f := newFixture(t)
	doc := f.write(knowledge.Doc, f.project.ID, "run.md", "# Run")
	other := f.write(knowledge.Doc, f.project.ID, "other.md", "# Other")
	made, err := f.d.Blocks.Apply(f.ctx, blocks.Change{Blocks: []blocks.Block{
		{ID: -1, Kind: blocks.Group, ProjectID: f.project.ID, Name: "How", Library: true, Blocks: []int64{-2}},
		{ID: -2, Kind: blocks.Text, ProjectID: f.project.ID, Name: "Run", Text: "As @run says."},
	}})
	f.must(err)

	f.must(f.d.Blocks.Share(f.ctx, made[-1]))

	l, err := f.d.Blocks.Layout(f.ctx)
	f.must(err)
	for _, id := range made {
		if b, ok := find(l.Blocks, id); !ok || b.ProjectID != 0 {
			t.Fatalf("block %+v", b)
		}
	}
	for _, i := range f.registry().Items {
		if i.ID == doc.ID && i.ProjectID != 0 || i.ID == other.ID && i.ProjectID == 0 {
			t.Fatalf("item %+v", i)
		}
	}
}

func TestALookAtARepositorySaysWhichLinksLeadOutOfAFolder(t *testing.T) {
	f := newFixture(t)
	f.wiki()

	l, err := f.d.Knowledge.Look(f.ctx, skillsRepo+"/tree/main/docs", "")
	f.must(err)

	got := []string{}
	for _, d := range l.Folders {
		s := d.Dir
		for _, o := range d.Out {
			s += " " + o.From + ">" + o.To
		}
		got = append(got, s)
	}
	if l.Ref != "main" || l.Dir != "docs" || strings.Join(got, "|") != "|docs|docs/api login.md>docs/security/tokens.md|docs/security" || l.Folders[1].Docs != 5 {
		t.Fatalf("look %+v", l)
	}
}

func TestEveryAgentIsSeenWithWhatItLacks(t *testing.T) {
	f := newFixture(t)
	me := config.DefaultPersona().Name
	f.wiki()
	b := f.tell(me, 0, "API", "Read @api-docs.")

	as, err := f.d.Runs.Agents(f.ctx)
	f.must(err)

	if len(as) != 1 || as[0].Persona != me || as[0].ProjectID != f.project.ID || len(as[0].Links) != 1 || as[0].Blocks[len(as[0].Blocks)-1] != b.ID {
		t.Fatalf("agents %+v", as)
	}
}
