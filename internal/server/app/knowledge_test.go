package app_test

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/bitbyone/uniflow/internal/server/core/blocks"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/knowledge"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
)

const skillsRepo = "https://github.com/example/skills"

func skillText(name, about string) string {
	return "---\nname: " + name + "\ndescription: " + about + "\n---\n# " + name + "\n"
}

func TestASourceOffersTheSkillsOfARepository(t *testing.T) {
	f := newFixture(t)
	f.repos.commit("main", map[string]string{
		"skills/review/SKILL.md":      skillText("review", "Reviews a change"),
		"skills/review/run.sh":        "#!/bin/sh\n",
		"skills/review/sub/SKILL.md":  skillText("sub", "Part of review"),
		"skills/not one/SKILL.md":     skillText("x", "x"),
		"other/deploy/SKILL.md":       skillText("deploy", "Elsewhere"),
		"skills/README.md":            "# Skills",
		"skills/node_modules/a/x.txt": "",
	})

	src, err := f.d.Knowledge.AddSource(f.ctx, knowledge.Source{Kind: knowledge.Skill, URL: skillsRepo + "/tree/main/skills"})
	f.must(err)

	if src.URL != skillsRepo || src.Ref != "main" || src.Dir != "skills" || src.Commit == "" || len(src.Skipped) != 1 {
		t.Fatalf("source %+v", src)
	}
	is := f.registry().Items
	if len(is) != 1 || is[0].Name != "review" || is[0].Description != "Reviews a change" {
		t.Fatalf("items %+v", is)
	}
	_, files, err := f.d.Knowledge.Item(f.ctx, is[0].ID)
	f.must(err)
	if len(files) != 3 {
		t.Fatalf("files %+v", files)
	}
	if _, err := f.d.Knowledge.AddSource(f.ctx, src); !errors.Is(err, core.ErrConflict) {
		t.Fatalf("the same source again: %v", err)
	}
}

func TestAnAddressWithACredentialOrOfNoForgeIsRefused(t *testing.T) {
	f := newFixture(t)
	for _, url := range []string{"https://me:pass@github.com/x/y", "https://token@github.com/x/y", "file:///etc", "ext::sh -c id", "--upload-pack=x", "/etc"} {
		_, err := f.d.Knowledge.AddSource(f.ctx, knowledge.Source{Kind: knowledge.Doc, URL: url})
		if !errors.Is(err, core.ErrInvalid) || strings.Contains(err.Error(), "pass@") {
			t.Errorf("%s: %v", url, err)
		}
	}
}

func TestSkillsWaitForThePersonToTakeAnUpdate(t *testing.T) {
	f := newFixture(t)
	f.repos.commit("main", map[string]string{"a/SKILL.md": skillText("a", "one"), "old/SKILL.md": skillText("old", "goes")})
	src, err := f.d.Knowledge.AddSource(f.ctx, knowledge.Source{Kind: knowledge.Skill, URL: skillsRepo})
	f.must(err)
	f.repos.commit("main", map[string]string{"a/SKILL.md": skillText("a", "two"), "new/SKILL.md": skillText("new", "comes")})

	f.must(f.d.Knowledge.Check(f.ctx, src.ID))

	r := f.registry()
	if r.Sources[0].Update == "" || len(r.Items) != 2 || r.Items[0].Description != "one" {
		t.Fatalf("taken without the person: %+v", r)
	}
	changes, err := f.d.Knowledge.Changes(f.ctx, src.ID)
	f.must(err)
	got := []string{}
	for _, c := range changes {
		got = append(got, string(c.How)+" "+c.Name)
	}
	if strings.Join(got, ", ") != "changed a, added new, removed old" {
		t.Fatalf("changes %v", got)
	}
	if d := changes[0].Files[0].Diff; !slices.Contains(d, "-description: one") || !slices.Contains(d, "+description: two") || !slices.Contains(d, " name: a") {
		t.Fatalf("diff %q", d)
	}
	if err := f.d.Knowledge.Update(f.ctx, src.ID, src.Commit); !errors.Is(err, core.ErrConflict) {
		t.Fatalf("an update the person has not seen: %v", err)
	}

	f.must(f.d.Knowledge.Update(f.ctx, src.ID, r.Sources[0].Update))

	r = f.registry()
	if r.Sources[0].Update != "" || r.Sources[0].Commit == src.Commit || r.Items[0].Description != "two" || r.Items[1].Name != "new" {
		t.Fatalf("not taken: %+v", r)
	}
}

func TestDocumentsFollowTheirBranch(t *testing.T) {
	f := newFixture(t)
	f.repos.commit("main", map[string]string{"docs/a.md": "# A", "docs/old.md": "# Old", "docs/x.png": "", "README.md": "# No"})
	src, err := f.d.Knowledge.AddSource(f.ctx, knowledge.Source{Kind: knowledge.Doc, URL: skillsRepo, Dir: "/docs/"})
	f.must(err)
	f.repos.commit("main", map[string]string{"docs/a.md": "# A2", "docs/sub/new.md": "# New"})

	f.must(f.d.Knowledge.Check(f.ctx, src.ID))

	got := []string{}
	for _, i := range f.registry().Items {
		got = append(got, i.Name+": "+i.Description)
	}
	if strings.Join(got, ", ") != "a.md: A2, sub/new.md: New" {
		t.Fatalf("documents %v", got)
	}

	f.repos.err = errors.New("no network")
	f.must(f.d.Knowledge.Check(f.ctx, src.ID))
	r := f.registry()
	if r.Sources[0].Error != "no network" || len(r.Items) != 2 {
		t.Fatalf("a failed check: %+v", r)
	}
	f.repos.err = nil
	f.must(f.d.Knowledge.Check(f.ctx, src.ID))
	if e := f.registry().Sources[0].Error; e != "" {
		t.Fatalf("error stays: %s", e)
	}
}

func TestARunGetsWhatItsPersonaAndItsTeamWereGiven(t *testing.T) {
	f := newFixture(t)
	other, err := f.d.Projects.Save(f.ctx, projects.Project{Name: "other", Env: "dev", Persona: "engineer"})
	f.must(err)
	_, err = f.d.Config.SavePersona(f.ctx, config.Persona{Name: "reviewer", DisplayName: "Reviewer", Agent: "claude"})
	f.must(err)
	f.repos.commit("main", map[string]string{"docs/api.md": "# The API", "docs/db.md": "# The database"})
	docs, err := f.d.Knowledge.AddSource(f.ctx, knowledge.Source{Kind: knowledge.Doc, URL: skillsRepo, Dir: "docs"})
	f.must(err)
	everywhere := f.write(knowledge.Skill, 0, "", skillText("commit", "Writes commits"))
	mine := f.write(knowledge.Doc, f.project.ID, "rules", "# Rules\nAlways test.")
	not := f.write(knowledge.Skill, 0, "", skillText("others", "Not for this one"))
	for _, a := range []struct {
		at blocks.Level
		b  blocks.Block
	}{
		{blocks.Level{Persona: "engineer"}, blocks.Block{Kind: blocks.Skill, ItemID: everywhere.ID}},
		{blocks.Level{ProjectID: f.project.ID}, blocks.Block{Kind: blocks.Doc, ItemID: mine.ID}},
		{blocks.Level{Persona: "engineer", ProjectID: f.project.ID}, blocks.Block{Kind: blocks.Doc, SourceID: docs.ID}},
		{blocks.Level{Persona: "reviewer"}, blocks.Block{Kind: blocks.Skill, ItemID: not.ID}},
		{blocks.Level{ProjectID: other.ID}, blocks.Block{Kind: blocks.Skill, ItemID: not.ID}},
	} {
		_, err := f.place(a.at.Persona, a.at.ProjectID, a.b)
		f.must(err)
	}
	f.worker("w1", 1)

	f.open("Do it")

	start := f.gw.lastStart(t)
	if !start.Files {
		t.Fatal("the worker is not told of files")
	}
	files, err := f.d.Runs.Files(f.ctx, "w1", start.RunID)
	f.must(err)
	paths := []string{}
	for _, file := range files {
		paths = append(paths, file.Path)
	}
	want := ".claude/skills/commit/SKILL.md, uniflow-knowledge/rules.md, uniflow-knowledge/skills/docs/api.md, uniflow-knowledge/skills/docs/db.md"
	if strings.Join(paths, ", ") != want {
		t.Fatalf("files %v", paths)
	}
	for _, s := range []string{"commit: Writes commits", "`uniflow-knowledge/skills/docs/` - (2 documents)", "`uniflow-knowledge/rules.md` - Rules"} {
		if !strings.Contains(start.Prompt, s) {
			t.Errorf("the prompt lacks %q", s)
		}
	}
	if strings.Contains(start.Prompt, "others") {
		t.Error("the prompt tells of a skill given to others")
	}
	if _, err := f.d.Runs.Files(f.ctx, "w2", start.RunID); !errors.Is(err, core.ErrConflict) {
		t.Fatalf("another worker's run: %v", err)
	}

	// What changes later is not the run's.
	_, err = f.d.Knowledge.Write(f.ctx, knowledge.Item{ID: mine.ID, Name: "rules"}, "# Rules\nNever mind.")
	f.must(err)
	f.must(f.d.Knowledge.RemoveSource(f.ctx, docs.ID))
	files, err = f.d.Runs.Files(f.ctx, "w1", start.RunID)
	f.must(err)
	if len(files) != 4 || !strings.Contains(string(files[1].Data), "Always test.") {
		t.Fatalf("the run's files changed: %+v", files)
	}
}

func TestTheSkillGivenMoreNarrowlyWinsOverOneOfTheSameName(t *testing.T) {
	f := newFixture(t)
	wide := f.write(knowledge.Skill, 0, "", skillText("review", "For all"))
	narrow := f.write(knowledge.Skill, f.project.ID, "", skillText("review", "For the project"))
	f.give(wide, "engineer", 0)
	f.give(narrow, "", f.project.ID)
	f.worker("w1", 1)

	f.open("Do it")

	given, err := f.d.Knowledge.Given(f.ctx, f.gw.lastStart(t).RunID)
	f.must(err)
	if len(given) != 1 || given[0].Description != "For the project" {
		t.Fatalf("given %+v", given)
	}
}

func TestAProjectsItemIsItsOwnUntilMadeGlobal(t *testing.T) {
	f := newFixture(t)
	other, err := f.d.Projects.Save(f.ctx, projects.Project{Name: "other", Env: "dev", Persona: "engineer"})
	f.must(err)
	item := f.write(knowledge.Skill, f.project.ID, "", skillText("mine", "Mine"))
	f.give(item, "", f.project.ID)
	skill := blocks.Block{Kind: blocks.Skill, ItemID: item.ID}
	for _, at := range []blocks.Level{{ProjectID: other.ID}, {Persona: "engineer"}} {
		if _, err := f.place(at.Persona, at.ProjectID, skill); !errors.Is(err, core.ErrInvalid) {
			t.Fatalf("given outside of its project: %v", err)
		}
	}

	f.must(f.d.Knowledge.ShareItem(f.ctx, item.ID))

	_, err = f.place("", other.ID, skill)
	f.must(err)
	l, err := f.d.Blocks.Layout(f.ctx)
	f.must(err)
	if len(l.Blocks) != 3 || len(l.Lists) != 3 {
		t.Fatalf("layout %+v", l)
	}
}

func TestAWrittenSkillSaysWhatItIsFor(t *testing.T) {
	f := newFixture(t)
	for _, text := range []string{"", "# No front matter", "---\nname: x\n---\n", "---\nname: ../x\ndescription: y\n---\n"} {
		if _, err := f.d.Knowledge.Write(f.ctx, knowledge.Item{Kind: knowledge.Skill}, text); !errors.Is(err, core.ErrInvalid) {
			t.Errorf("%q: %v", text, err)
		}
	}
	if _, err := f.d.Knowledge.Write(f.ctx, knowledge.Item{Kind: knowledge.Doc, Name: "../x.md"}, "text"); !errors.Is(err, core.ErrInvalid) {
		t.Errorf("a document's name: %v", err)
	}
}

func (f *fixture) registry() knowledge.Registry {
	f.t.Helper()
	r, err := f.d.Knowledge.Registry(f.ctx)
	f.must(err)
	return r
}

func (f *fixture) write(kind knowledge.Kind, project int64, name, text string) knowledge.Item {
	f.t.Helper()
	i, err := f.d.Knowledge.Write(f.ctx, knowledge.Item{Kind: kind, ProjectID: project, Name: name}, text)
	f.must(err)
	return i
}

// fakeRepositories is one repository, whatever the address.
type fakeRepositories struct {
	refs  map[string]string
	trees map[string]fakeTree
	err   error
}

// commit puts files on a branch, the default one too.
func (r *fakeRepositories) commit(branch string, files map[string]string) {
	if r.refs == nil {
		r.refs, r.trees = map[string]string{}, map[string]fakeTree{}
	}
	id := fmt.Sprintf("%040d", len(r.trees)+1)
	r.refs[branch], r.refs[""], r.trees[id] = id, id, files
}

func (r *fakeRepositories) Refs(context.Context, string) (map[string]string, error) {
	return maps.Clone(r.refs), r.err
}

func (r *fakeRepositories) Open(_ context.Context, _, commit string) (knowledge.Tree, error) {
	return r.trees[commit], r.err
}

type fakeTree map[string]string

func (t fakeTree) Entries() []knowledge.Entry {
	out := []knowledge.Entry{}
	for _, p := range slices.Sorted(maps.Keys(t)) {
		out = append(out, knowledge.Entry{Path: p, Size: int64(len(t[p]))})
	}
	return out
}

func (t fakeTree) Read(_ context.Context, paths []string) (map[string][]byte, error) {
	out := map[string][]byte{}
	for _, p := range paths {
		out[p] = []byte(t[p])
	}
	return out, nil
}

func (t fakeTree) Close() error { return nil }
