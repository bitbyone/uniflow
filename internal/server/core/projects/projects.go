// Package projects holds projects: a Slack channel, the repositories it is
// about, the unibox env its runs use and the personas that work on it, a
// lead and its team.
package projects

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/bitbyone/uniflow/internal/server/core"
)

type Project struct {
	ID           int64  `json:"id" yaml:"id"`
	Name         string `json:"name" yaml:"name"`
	SlackChannel string `json:"slack_channel" yaml:"slack_channel"`
	Repos        []Repo `json:"repos" yaml:"repos"`
	Env          string `json:"env" yaml:"env"`
	// Persona leads its threads unless one names another of its team.
	Persona string `json:"persona" yaml:"persona"`
	// Team are the other personas that may take part in its threads.
	Team []string `json:"team" yaml:"team,omitempty"`
	// Flows are how its threads may go, step by step; a thread runs
	// DefaultFlow unless it names another, and none, "", leaves it to the
	// lead.
	Flows       []Flow `json:"flows" yaml:"flows,omitempty"`
	DefaultFlow string `json:"default_flow" yaml:"default_flow,omitempty"`
	// Room makes it a room: a channel outside the projects, where company
	// agents answer, plan uniflow's configuration and hand work to the
	// projects (ADR 0029). It stays what it was made as.
	Room      bool      `json:"room" yaml:"room,omitempty"`
	CreatedAt time.Time `json:"created_at" yaml:"created_at"`
}

// What it is, as a person says it.
func (p Project) What() string {
	if p.Room {
		return "room"
	}
	return "project"
}

// Members are the lead and the team.
func (p Project) Members() []string { return append([]string{p.Persona}, p.Team...) }

// Member reports whether a persona is the project's lead or on its team.
func (p Project) Member(persona string) bool { return slices.Contains(p.Members(), persona) }

// addressed is what follows the name in a message that starts by naming
// someone: "architect: …" or "Architect, …", and after an @ a space too.
var addressed = regexp.MustCompile(`^(\s*[:,]|\s)`)

// Addressee is the member of the project a message starts by naming, if
// it names one: by its id, or by the name people see, from names.
func (p Project) Addressee(text string, names map[string]string) (string, bool) {
	text, at := strings.CutPrefix(strings.TrimSpace(text), "@")
	is := func(name string) bool {
		said, n := []rune(text), len([]rune(name))
		if name == "" || len(said) <= n || !strings.EqualFold(string(said[:n]), name) {
			return false
		}
		end := addressed.FindString(string(said[n:]))
		// Without an @, only a name followed by a colon or comma counts: a
		// sentence may start with a word that is a persona's name.
		return end != "" && (at || strings.TrimSpace(end) != "")
	}
	// An id is one persona's alone, so it goes before a name.
	for _, m := range p.Members() {
		if is(m) {
			return m, true
		}
	}
	for _, m := range p.Members() {
		if is(names[m]) {
			return m, true
		}
	}
	return "", false
}

type Repo struct {
	URL        string `json:"url" yaml:"url"`
	BaseBranch string `json:"base_branch" yaml:"base_branch"`
}

type Store interface {
	CreateProject(ctx context.Context, p *Project) error
	UpdateProject(ctx context.Context, p Project) error
	GetProject(ctx context.Context, id int64) (Project, error)
	ListProjects(ctx context.Context) ([]Project, error)
	ProjectBySlackChannel(ctx context.Context, channel string) (Project, error)
}

// Personas says which personas are company agents, and what people call
// them. Implemented by config.
type Personas interface {
	IsCompany(ctx context.Context, name string) (bool, error)
	DisplayNames(ctx context.Context) (map[string]string, error)
}

type Service struct {
	store    Store
	tx       core.TxRunner
	pub      core.Publisher
	personas Personas
}

func NewService(store Store, tx core.TxRunner, pub core.Publisher, personas Personas) *Service {
	return &Service{store: store, tx: tx, pub: pub, personas: personas}
}

func (s *Service) List(ctx context.Context) ([]Project, error) { return s.store.ListProjects(ctx) }

func (s *Service) Get(ctx context.Context, id int64) (Project, error) {
	return s.store.GetProject(ctx, id)
}

func (s *Service) BySlackChannel(ctx context.Context, channel string) (Project, error) {
	return s.store.ProjectBySlackChannel(ctx, channel)
}

// Addressee is the member of a project a message starts by naming, if it
// names one.
func (s *Service) Addressee(ctx context.Context, p Project, text string) (string, bool, error) {
	names, err := s.personas.DisplayNames(ctx)
	if err != nil {
		return "", false, err
	}
	name, ok := p.Addressee(text, names)
	return name, ok, nil
}

// NameOf is what people call a persona, given by its id.
func (s *Service) NameOf(ctx context.Context, persona string) (string, error) {
	names, err := s.personas.DisplayNames(ctx)
	return names[persona], err
}

// Save creates a project (ID 0) or replaces one.
func (s *Service) Save(ctx context.Context, p Project) (Project, error) {
	if err := normalize(&p); err != nil {
		return p, err
	}
	err := core.Commit(ctx, s.tx, s.pub, func(ctx context.Context) error {
		if p.SlackChannel != "" {
			other, err := s.store.ProjectBySlackChannel(ctx, p.SlackChannel)
			if err == nil && other.ID != p.ID {
				return fmt.Errorf("channel %s belongs to project %s: %w", p.SlackChannel, other.Name, core.ErrConflict)
			}
		}
		if err := s.fits(ctx, p); err != nil {
			return err
		}
		var err error
		if p.ID == 0 {
			err = s.store.CreateProject(ctx, &p)
		} else {
			err = s.store.UpdateProject(ctx, p)
		}
		core.OutboxFrom(ctx).Publish(core.LiveEvent{Kind: core.LiveConfigUpdated})
		return err
	})
	return p, err
}

// fits reports whether a project stays what it was made as, and is led
// and worked on by personas of its kind.
func (s *Service) fits(ctx context.Context, p Project) error {
	if p.ID != 0 {
		was, err := s.store.GetProject(ctx, p.ID)
		if err != nil {
			return err
		}
		if was.Room != p.Room {
			return fmt.Errorf("%s stays the %s it was made as: %w", p.Name, was.What(), core.ErrConflict)
		}
	}
	for _, m := range p.Members() {
		company, err := s.personas.IsCompany(ctx, m)
		if err != nil {
			return fmt.Errorf("%s %s: %w: %w", p.What(), p.Name, err, core.ErrInvalid)
		}
		if company && !p.Room {
			return fmt.Errorf("%s is a company agent, and works in rooms, not in project %s: %w", m, p.Name, core.ErrInvalid)
		}
		if !company && p.Room {
			return fmt.Errorf("%s works in projects; room %s takes company agents: %w", m, p.Name, core.ErrInvalid)
		}
	}
	return nil
}

func normalize(p *Project) error {
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" {
		return fmt.Errorf("%s needs a name: %w", p.What(), core.ErrInvalid)
	}
	if p.Room && (len(p.Repos) > 0 || len(p.Flows) > 0) {
		return fmt.Errorf("room %s has no repositories and no flows: %w", p.Name, core.ErrInvalid)
	}
	if p.Env == "" {
		return fmt.Errorf("%s %s needs a unibox env: %w", p.What(), p.Name, core.ErrInvalid)
	}
	if p.Persona == "" {
		return fmt.Errorf("%s %s needs a lead persona: %w", p.What(), p.Name, core.ErrInvalid)
	}
	team := []string{}
	for _, t := range p.Team {
		t = strings.TrimSpace(t)
		if t != "" && t != p.Persona && !slices.Contains(team, t) {
			team = append(team, t)
		}
	}
	p.Team = team
	names := map[string]bool{}
	for i := range p.Flows {
		f, errs := ParseFlow(p.Flows[i].Source, *p)
		if len(errs) > 0 {
			return fmt.Errorf("project %s, flow %d: %s: %w", p.Name, i+1, strings.Join(errs, "; "), core.ErrInvalid)
		}
		if names[f.Name] {
			return fmt.Errorf("project %s has two flows named %s: %w", p.Name, f.Name, core.ErrInvalid)
		}
		names[f.Name] = true
		p.Flows[i].Name = f.Name
	}
	if p.DefaultFlow != "" && !names[p.DefaultFlow] {
		return fmt.Errorf("project %s has no flow %s to run by default: %w", p.Name, p.DefaultFlow, core.ErrInvalid)
	}
	for i := range p.Repos {
		r := &p.Repos[i]
		r.URL = strings.TrimSpace(r.URL)
		if r.URL == "" {
			return fmt.Errorf("project %s: repository %d has no URL: %w", p.Name, i+1, core.ErrInvalid)
		}
	}
	return nil
}
