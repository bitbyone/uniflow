// Package projects holds projects: a Slack channel, the repositories it is
// about, the unibox env its runs use and the persona that works on it.
package projects

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/bitbyone/uniflow/internal/server/core"
)

type Project struct {
	ID           int64     `json:"id" yaml:"id"`
	Name         string    `json:"name" yaml:"name"`
	SlackChannel string    `json:"slack_channel" yaml:"slack_channel"`
	Repos        []Repo    `json:"repos" yaml:"repos"`
	Env          string    `json:"env" yaml:"env"`
	Persona      string    `json:"persona" yaml:"persona"`
	CreatedAt    time.Time `json:"created_at" yaml:"created_at"`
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

func normalize(p *Project) error {
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" {
		return fmt.Errorf("project needs a name: %w", core.ErrInvalid)
	}
	if p.Env == "" {
		return fmt.Errorf("project %s needs a unibox env: %w", p.Name, core.ErrInvalid)
	}
	if p.Persona == "" {
		return fmt.Errorf("project %s needs a persona: %w", p.Name, core.ErrInvalid)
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
