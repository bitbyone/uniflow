package blocks

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
)

// A text may hold placeholders, `{{personas.chief.name}}`, which a run has
// the value of instead (ADR 0032). Only these roots are uniflow's: anything
// else in double braces is the person's own, as is `${{ … }}`.
var placeholder = regexp.MustCompile(`\{\{\s*((?:me|project|personas|projects|mcp)\.[\p{L}\p{N}_.-]+)\s*\}\}`)

// placeholders calls f with the key of each, and puts what f says in its
// place.
func placeholders(text string, f func(key string) (string, bool)) string {
	var b strings.Builder
	end := 0
	for _, m := range placeholder.FindAllStringSubmatchIndex(text, -1) {
		if m[0] > 0 && text[m[0]-1] == '$' {
			continue
		}
		if said, ok := f(text[m[2]:m[3]]); ok {
			b.WriteString(text[end:m[0]])
			b.WriteString(said)
			end = m[1]
		}
	}
	return b.String() + text[end:]
}

// Of is what a placeholder is of.
type Of string

const (
	OfMe       Of = "me"
	OfProject  Of = "project"
	OfPersonas Of = "personas"
	OfProjects Of = "projects"
	OfRooms    Of = "rooms"
	OfMCP      Of = "mcp"
)

// Placeholder is one a text may hold.
type Placeholder struct {
	Key string `json:"key"`
	// Shown is the key as people read it: what is known by a number has
	// its name in it.
	Shown string `json:"shown"`
	Of    Of     `json:"of"`
	// ID tells apart those of one kind, Name is what they are called, and
	// Label what of them this says.
	ID    string `json:"id"`
	Name  string `json:"name"`
	Label string `json:"label"`
	// Value is what it stands for where it is asked, when that is one
	// thing there: whom a text is for is known only at a run.
	Value string `json:"value"`
	Known bool   `json:"known"`
}

// places are all the placeholders, with their values for a persona in a
// project, either of them not known.
func (c catalog) places(project projects.Project, me string) []Placeholder {
	names := map[string]string{}
	var self config.Persona
	for _, p := range c.personas {
		names[p.Name] = p.DisplayName
		if p.Name == me {
			self = p
		}
	}
	var out []Placeholder
	// add says some of one thing, by pairs of what and its value.
	add := func(of Of, id, name string, known bool, says ...[3]string) {
		root, shown := string(of), string(of)
		if of == OfRooms {
			root = string(OfProjects) // a room is kept as a project is
		}
		if id != "" {
			root, shown = root+"."+id, shown+"."+name
			if of == OfPersonas {
				shown = root
			}
		}
		for _, x := range says {
			out = append(out, Placeholder{Key: root + "." + x[0], Shown: shown + "." + x[0], Of: of, ID: id, Name: name, Label: x[1], Value: x[2], Known: known})
		}
	}
	work := func(p projects.Project) [][3]string {
		var team, repos []string
		for _, m := range p.Team {
			if m != p.Persona {
				team = append(team, names[m])
			}
		}
		for _, r := range p.Repos {
			repos = append(repos, r.URL)
		}
		says := [][3]string{{"name", "Name", p.Name}, {"lead", "Lead", names[p.Persona]}, {"team", "The others in it", strings.Join(team, ", ")}}
		if !p.Room {
			says = append(says, [3]string{"repositories", "Repositories", strings.Join(repos, ", ")})
		}
		return says
	}
	who := func(p config.Persona) [][3]string {
		return [][3]string{{"name", "Name", p.DisplayName}, {"description", "Description", p.Description}}
	}
	add(OfMe, "", "", self.Name != "", who(self)...)
	here := project
	here.Room = false // a text may be for either
	add(OfProject, "", "", project.ID != 0, work(here)...)
	for _, p := range c.personas {
		add(OfPersonas, p.Name, p.DisplayName, true, who(p)...)
	}
	for _, p := range c.projects {
		of := OfProjects
		if p.Room {
			of = OfRooms
		}
		add(of, strconv.FormatInt(p.ID, 10), p.Name, true, work(p)...)
	}
	for _, s := range c.mcp.Servers {
		add(OfMCP, strconv.FormatInt(s.ID, 10), s.Name, true, [3]string{"name", "Name", s.Name})
	}
	return out
}

// Placeholders are those a text may hold, with their values for a persona
// in a project; without either, what depends on it is not known.
func (s *Service) Placeholders(ctx context.Context, persona string, projectID int64) ([]Placeholder, error) {
	c, err := s.catalog(ctx)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(c.projects, func(p projects.Project) bool { return p.ID == projectID })
	if i < 0 {
		if projectID != 0 {
			return nil, fmt.Errorf("project %d: %w", projectID, core.ErrNotFound)
		}
		return c.places(projects.Project{}, persona), nil
	}
	return c.places(c.projects[i], persona), nil
}

// Filler puts the values for a persona in a project in place of a text's
// placeholders. One not known there stays as it is written, and one of a
// thing that is gone says so.
func (s *Service) Filler(ctx context.Context, persona string, projectID int64) (func(text string) string, error) {
	all, err := s.Placeholders(ctx, persona, projectID)
	if err != nil {
		return nil, err
	}
	at := map[string]Placeholder{}
	for _, p := range all {
		at[p.Key] = p
	}
	return func(text string) string {
		return placeholders(text, func(key string) (string, bool) {
			p, ok := at[key]
			if !ok {
				return key + " (not available)", true
			}
			return p.Value, p.Known
		})
	}, nil
}

// checkTexts reports a placeholder that stands for nothing in the texts
// being changed. In others it is of a thing that went since.
func (c catalog) checkTexts(bs []Block) error {
	there := map[string]bool{}
	for _, p := range c.places(projects.Project{}, "") {
		there[p.Key] = true
	}
	for _, b := range bs {
		bad := ""
		placeholders(b.Text, func(key string) (string, bool) {
			if bad == "" && !there[key] {
				bad = key
			}
			return "", false
		})
		if b.Kind == Text && bad != "" {
			return fmt.Errorf("%s: {{%s}} stands for nothing there is", b.Name, bad)
		}
	}
	return nil
}
