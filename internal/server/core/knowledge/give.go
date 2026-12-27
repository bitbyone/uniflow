package knowledge

import (
	"cmp"
	"context"
	"fmt"
	"path"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/bitbyone/uniflow/internal/server/core"
)

const (
	// docsDir is where a run has its documents, in the directory its agent
	// starts in, beside the repositories.
	docsDir = "uniflow-knowledge"
	// maxListed bounds how many documents a prompt names.
	maxListed = 200
)

// skillsDir is where an agent looks for skills in the directory it starts
// in.
func skillsDir(agent string) string {
	if agent == "claude" {
		return ".claude/skills"
	}
	return ".agents/skills"
}

// Choice is an item given to a persona in a project, and how it gets
// there.
type Choice struct {
	Given
	ItemID   int64 `json:"item_id"`
	SourceID int64 `json:"source_id"`
	// Blocks give it, the narrowest first.
	Blocks []int64 `json:"blocks"`
	// Folder is the source of a document given with all of its folder,
	// which the prompt names once.
	Folder int64 `json:"folder"`
	// InsteadOf says which item of its name, given more narrowly, the
	// persona gets and not this one; 0 is none.
	InsteadOf int64 `json:"instead_of"`
	// Prompt is what the prompt says of it.
	Prompt string `json:"prompt"`
	// Tokens are about what that takes, and OnUse what reading it adds.
	Tokens int64 `json:"tokens"`
	OnUse  int64 `json:"on_use"`
}

// Brief is all a persona gets in a project.
type Brief struct {
	// Choices holds also those that lost to one given more narrowly.
	Choices []Choice
	// Skills and Docs name what it gets, a line each.
	Skills, Docs string
	had          had
}

// Given are the items it gets.
func (b Brief) Given() []Given {
	out := []Given{}
	for _, c := range b.Choices {
		if c.InsteadOf == 0 {
			out = append(out, c.Given)
		}
	}
	return out
}

// Ref is a skill or a document a block gives: an item, or all of a
// source. Rank is how narrowly it is given: the higher, the narrower.
type Ref struct {
	Block    int64
	ItemID   int64
	SourceID int64
	Rank     int
}

// Brief settles what a run whose blocks give these would get now.
func (s *Service) Brief(ctx context.Context, agent string, refs []Ref) (Brief, error) {
	r, err := s.Registry(ctx)
	if err != nil {
		return Brief{}, err
	}
	b := Brief{Choices: choose(r, agent, refs)}
	b.had = newHad(r, b.Given())
	err = s.write(ctx, &b)
	return b, err
}

// Give keeps what a run gets.
func (s *Service) Give(ctx context.Context, runID int64, b Brief) error {
	return s.store.PutGiven(ctx, runID, b.Given())
}

// Given is what a run got.
func (s *Service) Given(ctx context.Context, runID int64) ([]Given, error) {
	return s.store.ListGiven(ctx, runID)
}

// RunFiles are the files a run gets, by where it has them.
func (s *Service) RunFiles(ctx context.Context, runID int64) ([]File, error) {
	given, err := s.store.ListGiven(ctx, runID)
	if err != nil {
		return nil, err
	}
	r, err := s.Registry(ctx)
	if err != nil {
		return nil, err
	}
	h, projects := newHad(r, given), map[int64]int64{}
	for _, i := range r.Items {
		projects[i.VersionID] = i.ProjectID
	}
	var out []File
	for _, g := range given {
		fs, err := s.store.Files(ctx, g.VersionID)
		if err != nil {
			return nil, err
		}
		for _, f := range fs {
			if g.Kind == Doc {
				f.Path = g.Path
				// One written in uniflow mentions others as texts do.
				if g.Commit == "" {
					f.Data = []byte(h.fill(string(f.Data), projects[g.VersionID]))
				}
			} else {
				f.Path = path.Join(g.Path, f.Path)
			}
			out = append(out, f)
		}
	}
	return out, nil
}

// choose is the union of what the blocks give. Of two skills of one name
// the one given more narrowly wins: agents take one of a name. The other
// comes along, saying which it lost to.
func choose(r Registry, agent string, refs []Ref) []Choice {
	as := slices.Clone(refs)
	slices.SortStableFunc(as, func(a, b Ref) int { return cmp.Compare(b.Rank, a.Rank) })
	roots := docRoots(r.Sources)
	out := []Choice{}
	taken := map[string]int{}
	lost := map[int64]int{}
	for _, a := range as {
		for _, i := range r.Items {
			if a.ItemID != i.ID && (a.SourceID == 0 || a.SourceID != i.SourceID) || i.VersionID == 0 {
				continue
			}
			g := Choice{ItemID: i.ID, SourceID: i.SourceID, Blocks: []int64{a.Block}, Given: Given{VersionID: i.VersionID, Kind: i.Kind, Name: i.Name, Description: i.Description, Commit: i.Commit, Hash: i.Hash,
				Size: i.Size, Path: path.Join(skillsDir(agent), i.Name)}}
			if i.Kind == Doc {
				g.Path, g.Folder = docPath(roots, i), a.SourceID
			}
			at, ok := taken[g.Path]
			switch {
			case !ok:
				taken[g.Path] = len(out)
			case out[at].ItemID == i.ID:
				out[at].Folder = cmp.Or(out[at].Folder, g.Folder)
				out[at].Blocks = append(out[at].Blocks, a.Block)
				continue
			default:
				if l, ok := lost[i.ID]; ok {
					out[l].Blocks = append(out[l].Blocks, a.Block)
					continue
				}
				lost[i.ID] = len(out)
				g.InsteadOf = out[at].ItemID
			}
			out = append(out, g)
		}
	}
	slices.SortStableFunc(out, func(a, b Choice) int { return cmp.Compare(a.Path, b.Path) })
	return out
}

// docRoots is where a run has each source's repository: its documents are
// there as they are in it, so that their links to one another hold, those
// of two sources of one repository too.
func docRoots(srcs []Source) map[int64]string {
	type repo struct{ url, ref string }
	first, names := map[repo]int64{}, map[string]int{}
	for _, s := range srcs {
		if s.Kind != Doc {
			continue
		}
		r := repo{s.URL, s.Ref}
		if _, ok := first[r]; !ok {
			names[repoName(s.URL)]++
		}
		if id := first[r]; id == 0 || s.ID < id {
			first[r] = s.ID
		}
	}
	out := map[int64]string{}
	for _, s := range srcs {
		if s.Kind != Doc {
			continue
		}
		name, id := repoName(s.URL), first[repo{s.URL, s.Ref}]
		many := names[name] > 1
		if !skillName.MatchString(name) {
			name, many = "source", true
		}
		if many {
			name += fmt.Sprintf("-%d", id)
		}
		out[s.ID] = path.Join(docsDir, name)
	}
	return out
}

// docPath is where a run has a document; one written in uniflow is in the
// directory itself.
func docPath(roots map[int64]string, i Item) string {
	if i.SourceID == 0 {
		return path.Join(docsDir, i.Name)
	}
	return path.Join(roots[i.SourceID], i.Path)
}

func folderPath(roots map[int64]string, s Source, sub string) string {
	return path.Join(roots[s.ID], s.Dir, sub)
}

// write says what to tell an agent of what it is given, and what that
// takes.
func (s *Service) write(ctx context.Context, b *Brief) error {
	var skills, read []*Choice
	for i := range b.Choices {
		switch c := &b.Choices[i]; {
		case c.InsteadOf != 0:
		case c.Kind == Skill:
			skills = append(skills, c)
		default:
			read = append(read, c)
		}
	}
	var out strings.Builder
	say := func(c *Choice, text string) {
		c.Prompt, c.Tokens = text, core.Tokens(text)
		out.WriteString(text)
	}
	for _, c := range skills {
		fs, err := s.store.Files(ctx, c.VersionID)
		if err != nil {
			return err
		}
		if i := slices.IndexFunc(fs, func(f File) bool { return f.Path == skillFile }); i >= 0 {
			c.OnUse = core.TokensOf(int64(len(fs[i].Data)))
		}
		say(c, listed(c.Given, c.Path+"/"+skillFile))
	}
	b.Skills = strings.TrimRight(out.String(), "\n")
	out.Reset()
	lines, folders := 0, map[int64]bool{}
	for _, c := range read {
		c.OnUse = core.TokensOf(c.Size)
		if folders[c.Folder] {
			continue
		}
		if lines++; lines > maxListed {
			continue
		}
		if c.Folder == 0 {
			say(c, listed(c.Given, c.Path))
			continue
		}
		folders[c.Folder] = true
		say(c, b.folder(c.Folder))
	}
	if lines > maxListed {
		fmt.Fprintf(&out, "- and %d more under %s/\n", lines-maxListed, docsDir)
	}
	b.Docs = strings.TrimRight(out.String(), "\n")
	return nil
}

// folder is what the prompt says of a folder: one line, however much is in
// it.
func (b Brief) folder(id int64) string {
	src := b.had.source(id)
	count, start, about := 0, "", src.Description
	for _, i := range b.had.reg.Items {
		if i.SourceID != id {
			continue
		}
		count++
		if strings.EqualFold(i.Name, "README.md") {
			start, about = i.Name, cmp.Or(about, i.Description)
		}
	}
	at := folderPath(b.had.roots, src, "")
	// A source may be one file.
	if count == 1 && b.had.paths[at] {
		return listed(Given{Kind: Doc, Description: about}, at)
	}
	what := "1 document"
	if count != 1 {
		what = fmt.Sprintf("%d documents", count)
	}
	if start != "" {
		what += ", start with " + start
	}
	return listed(Given{Kind: Doc, Description: strings.TrimPrefix(about+" ("+what+")", " ")}, at+"/")
}

func listed(g Given, at string) string {
	d := g.Description
	if utf8.RuneCountInString(d) > 300 {
		d = string([]rune(d)[:299]) + "…"
	}
	if g.Kind == Skill {
		d = strings.TrimSuffix(g.Name+": "+d, ": ")
	}
	if d == "" {
		return "- `" + at + "`\n"
	}
	return "- `" + at + "` - " + d + "\n"
}
