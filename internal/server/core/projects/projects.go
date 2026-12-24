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
	// Persona leads its tasks unless one names another of its team.
	Persona string `json:"persona" yaml:"persona"`
	// Team are the other personas that may take part in its tasks.
	Team []string `json:"team" yaml:"team,omitempty"`
	// Flows are how its tasks may go, step by step; a task runs
	// DefaultFlow unless it names another, and none, "", leaves it to the
	// lead.
	Flows       []Flow `json:"flows" yaml:"flows,omitempty"`
	DefaultFlow string `json:"default_flow" yaml:"default_flow,omitempty"`
	// Operator makes it uniflow's control project: its agents may plan
	// uniflow's configuration, which the person applies (ADR 0020).
	Operator  bool      `json:"operator" yaml:"operator,omitempty"`
	CreatedAt time.Time `json:"created_at" yaml:"created_at"`
}

// Members are the lead and the team.
func (p Project) Members() []string { return append([]string{p.Persona}, p.Team...) }

// Member reports whether a persona is the project's lead or on its team.
func (p Project) Member(persona string) bool { return slices.Contains(p.Members(), persona) }

// addressed is a message that starts by naming someone: "architect: …",
// "@architect …" or "Architect, …".
var addressed = regexp.MustCompile(`^\s*(@)?([A-Za-z][\w-]*)(\s*[:,]|\s)`)

// Addressee is the member of the project a message starts by naming, if
// it names one.
func (p Project) Addressee(text string) (string, bool) {
	m := addressed.FindStringSubmatch(text)
	if m == nil {
		return "", false
	}
	// Without an @, only a name followed by a colon or comma counts: a
	// sentence may start with a word that is a persona's name.
	if m[1] == "" && strings.TrimSpace(m[3]) == "" {
		return "", false
	}
	name := strings.ToLower(m[2])
	return name, p.Member(name)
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
	// Instructions are what a persona is told only in the project, "" when
	// nothing.
	Instructions(ctx context.Context, projectID int64, persona string) (string, error)
	PutInstructions(ctx context.Context, projectID int64, persona, text string) error
}

type Service struct {
	store Store
	tx    core.TxRunner
	pub   core.Publisher
}

func NewService(store Store, tx core.TxRunner, pub core.Publisher) *Service {
	return &Service{store: store, tx: tx, pub: pub}
}

func (s *Service) List(ctx context.Context) ([]Project, error) { return s.store.ListProjects(ctx) }

func (s *Service) Get(ctx context.Context, id int64) (Project, error) {
	return s.store.GetProject(ctx, id)
}

func (s *Service) BySlackChannel(ctx context.Context, channel string) (Project, error) {
	return s.store.ProjectBySlackChannel(ctx, channel)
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

// Instructions are what a persona is told only in the project, after its
// own.
func (s *Service) Instructions(ctx context.Context, projectID int64, persona string) (string, error) {
	return s.store.Instructions(ctx, projectID, persona)
}

// Instruct sets them; "" leaves the persona with its own.
func (s *Service) Instruct(ctx context.Context, projectID int64, persona, text string) error {
	return core.Commit(ctx, s.tx, s.pub, func(ctx context.Context) error {
		p, err := s.store.GetProject(ctx, projectID)
		if err != nil {
			return err
		}
		if !p.Member(persona) {
			return fmt.Errorf("%s is not on the team of %s: %w", persona, p.Name, core.ErrInvalid)
		}
		core.OutboxFrom(ctx).Publish(core.LiveEvent{Kind: core.LiveConfigUpdated})
		return s.store.PutInstructions(ctx, projectID, persona, strings.TrimSpace(text))
	})
}

func normalize(p *Project) error {
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" {
		return fmt.Errorf("project needs a name: %w", core.ErrInvalid)
	}
	if p.Env == "" {
		return fmt.Errorf("project %s needs a unibox env: %w", p.Name, core.ErrInvalid)
	}
	if p.Persona == "" {
		return fmt.Errorf("project %s needs a lead persona: %w", p.Name, core.ErrInvalid)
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
