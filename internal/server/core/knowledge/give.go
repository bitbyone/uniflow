package knowledge

import (
	"cmp"
	"context"
	"fmt"
	"path"
	"slices"
	"strings"
	"unicode/utf8"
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

// Give settles what a run of a persona in a project gets, keeps it as the
// run's, and says what to add to its prompt.
func (s *Service) Give(ctx context.Context, runID int64, persona, agent string, projectID int64) ([]Given, string, error) {
	r, err := s.Registry(ctx)
	if err != nil {
		return nil, "", err
	}
	given := choose(r, persona, agent, projectID)
	if err := s.store.PutGiven(ctx, runID, given); err != nil {
		return nil, "", err
	}
	text, err := s.brief(ctx, given)
	return given, text, err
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
// one given more narrowly wins: agents take one of a name.
func choose(r Registry, persona, agent string, projectID int64) []Given {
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
	out := []Given{}
	taken := map[string]int{}
	for _, a := range as {
		for _, i := range r.Items {
			if a.ItemID != i.ID && (a.SourceID == 0 || a.SourceID != i.SourceID) || i.VersionID == 0 {
				continue
			}
			g := Given{VersionID: i.VersionID, Kind: i.Kind, Name: i.Name, Description: i.Description, Commit: i.Commit, Hash: i.Hash,
				Always: a.Always, Size: i.Size, Path: path.Join(skillsDir(agent), i.Name)}
			if i.Kind == Doc {
				g.Path = path.Join(docsDir, dirs[i.SourceID], i.Name)
			}
			if at, ok := taken[g.Path]; ok {
				if out[at].VersionID == g.VersionID && a.Always {
					out[at].Always = true
				}
				continue
			}
			taken[g.Path] = len(out)
			out = append(out, g)
		}
	}
	slices.SortStableFunc(out, func(a, b Given) int { return cmp.Compare(a.Path, b.Path) })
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

// brief tells an agent what it was given.
func (s *Service) brief(ctx context.Context, given []Given) (string, error) {
	var skills, read, whole []Given
	room := int64(maxInPrompt)
	for _, g := range given {
		switch {
		case g.Kind == Skill:
			skills = append(skills, g)
		case g.Always && g.Size <= room:
			room -= g.Size
			whole = append(whole, g)
		default:
			read = append(read, g)
		}
	}
	var b strings.Builder
	if len(skills) > 0 {
		b.WriteString("\n\n# Your skills\nThese are installed for you. When one fits what you do, use it: if you do not have it loaded, read its SKILL.md first.\n")
		for _, g := range skills {
			b.WriteString(listed(g, g.Path+"/"+skillFile))
		}
	}
	if len(read) > 0 {
		b.WriteString("\n\n# The knowledge base\nDocuments you were given, in the directory you started in. Read the ones that bear on the task before you work; they are for reading only.\n")
		for i, g := range read {
			if i == maxListed {
				fmt.Fprintf(&b, "- and %d more under %s/\n", len(read)-i, docsDir)
				break
			}
			b.WriteString(listed(g, g.Path))
		}
	}
	if len(whole) > 0 {
		b.WriteString("\n\n# What you always go by\n")
	}
	for _, g := range whole {
		fs, err := s.store.Files(ctx, g.VersionID)
		if err != nil {
			return "", err
		}
		for _, f := range fs {
			fmt.Fprintf(&b, "\n<document path=%q>\n%s\n</document>\n", g.Path, strings.TrimSpace(strings.ToValidUTF8(string(f.Data), "")))
		}
	}
	return strings.TrimRight(b.String(), "\n"), nil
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
