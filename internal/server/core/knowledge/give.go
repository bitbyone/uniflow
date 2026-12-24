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
	// maxInPrompt bounds the documents put in a prompt; what does not fit
	// is there to be read.
	maxInPrompt = 200 << 10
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
	// Assignments give it, the narrowest first.
	Assignments []int64 `json:"assignments"`
	// InsteadOf says which item of its name, given more narrowly, the
	// persona gets and not this one; 0 is none.
	InsteadOf int64 `json:"instead_of"`
	// Prompt is what the prompt says of it: a line, or a whole document.
	Prompt string `json:"prompt"`
	// Tokens are about what that takes, and OnUse what reading it adds.
	Tokens int64 `json:"tokens"`
	OnUse  int64 `json:"on_use"`
}

// Brief is all a persona gets in a project.
type Brief struct {
	// Choices holds also those that lost to one given more narrowly.
	Choices []Choice
	// Skills and Docs are what to add to the prompt.
	Skills, Docs string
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

// Brief settles what a run of a persona in a project would get now.
func (s *Service) Brief(ctx context.Context, persona, agent string, projectID int64) (Brief, error) {
	r, err := s.Registry(ctx)
	if err != nil {
		return Brief{}, err
	}
	b := Brief{Choices: choose(r, persona, agent, projectID)}
	return b, s.write(ctx, &b)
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
	var out []File
	for _, g := range given {
		fs, err := s.store.Files(ctx, g.VersionID)
		if err != nil {
			return nil, err
		}
		for _, f := range fs {
			if g.Kind == Doc {
				f.Path = g.Path
			} else {
				f.Path = path.Join(g.Path, f.Path)
			}
			out = append(out, f)
		}
	}
	return out, nil
}

// choose is the union of what is given to the persona, to the project's
// team, and to the persona in the project. Of two skills of one name the
// one given more narrowly wins: agents take one of a name. The other comes
// along, saying which it lost to.
func choose(r Registry, persona, agent string, projectID int64) []Choice {
	as := slices.DeleteFunc(slices.Clone(r.Assignments), func(a Assignment) bool {
		return a.Persona != "" && a.Persona != persona || a.ProjectID != 0 && a.ProjectID != projectID
	})
	narrow := func(a Assignment) int {
		n := 0
		if a.ProjectID != 0 {
			n += 2
		}
		if a.Persona != "" {
			n++
		}
		return -n
	}
	slices.SortStableFunc(as, func(a, b Assignment) int { return cmp.Compare(narrow(a), narrow(b)) })
	dirs := docDirs(r.Sources)
	out := []Choice{}
	taken := map[string]int{}
	lost := map[int64]int{}
	for _, a := range as {
		for _, i := range r.Items {
			if a.ItemID != i.ID && (a.SourceID == 0 || a.SourceID != i.SourceID) || i.VersionID == 0 {
				continue
			}
			g := Choice{ItemID: i.ID, SourceID: i.SourceID, Assignments: []int64{a.ID}, Given: Given{VersionID: i.VersionID, Kind: i.Kind, Name: i.Name, Description: i.Description, Commit: i.Commit, Hash: i.Hash,
				Always: a.Always, Size: i.Size, Path: path.Join(skillsDir(agent), i.Name)}}
			if i.Kind == Doc {
				g.Path = path.Join(docsDir, dirs[i.SourceID], i.Name)
			}
			at, ok := taken[g.Path]
			switch {
			case !ok:
				taken[g.Path] = len(out)
			case out[at].ItemID == i.ID:
				out[at].Always = out[at].Always || a.Always
				out[at].Assignments = append(out[at].Assignments, a.ID)
				continue
			default:
				if l, ok := lost[i.ID]; ok {
					out[l].Assignments = append(out[l].Assignments, a.ID)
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

// docDirs names each source's directory of documents by its repository;
// those written in uniflow are in the directory itself.
func docDirs(srcs []Source) map[int64]string {
	names := map[string]int{}
	for _, s := range srcs {
		names[repoName(s.URL)]++
	}
	out := map[int64]string{}
	for _, s := range srcs {
		out[s.ID] = repoName(s.URL)
		if !skillName.MatchString(out[s.ID]) {
			out[s.ID] = fmt.Sprintf("source-%d", s.ID)
		}
		if names[out[s.ID]] > 1 {
			out[s.ID] += fmt.Sprintf("-%d", s.ID)
		}
	}
	return out
}

// write says what to tell an agent of what it is given, and what that
// takes.
func (s *Service) write(ctx context.Context, b *Brief) error {
	var skills, read, whole []*Choice
	room := int64(maxInPrompt)
	for i := range b.Choices {
		c := &b.Choices[i]
		switch {
		case c.InsteadOf != 0:
		case c.Kind == Skill:
			skills = append(skills, c)
		case c.Always && c.Size <= room:
			room -= c.Size
			whole = append(whole, c)
		default:
			read = append(read, c)
		}
	}
	var out strings.Builder
	say := func(c *Choice, text string) {
		c.Prompt, c.Tokens = text, core.Tokens(text)
		out.WriteString(text)
	}
	if len(skills) > 0 {
		out.WriteString("\n\n# Your skills\nThese are installed for you. When one fits what you do, use it: if you do not have it loaded, read its SKILL.md first.\n")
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
	if len(read) > 0 {
		out.WriteString("\n\n# The knowledge base\nDocuments you were given, in the directory you started in. Read the ones that bear on the task before you work; they are for reading only.\n")
	}
	for i, c := range read {
		c.OnUse = core.TokensOf(c.Size)
		switch {
		case i < maxListed:
			say(c, listed(c.Given, c.Path))
		case i == maxListed:
			fmt.Fprintf(&out, "- and %d more under %s/\n", len(read)-i, docsDir)
		}
	}
	if len(whole) > 0 {
		out.WriteString("\n\n# What you always go by\n")
	}
	for _, c := range whole {
		fs, err := s.store.Files(ctx, c.VersionID)
		if err != nil {
			return err
		}
		for _, f := range fs {
			say(c, fmt.Sprintf("\n<document path=%q>\n%s\n</document>\n", c.Path, strings.TrimSpace(strings.ToValidUTF8(string(f.Data), ""))))
		}
	}
	b.Docs = strings.TrimRight(out.String(), "\n")
	return nil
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
