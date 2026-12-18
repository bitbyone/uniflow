package config

import (
	"context"
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/bitbyone/uniflow/internal/server/core"
)

// Env is a unibox env that runs use: an sbxenv file of a repository of
// them. Projects and workers name it; a worker that does not know it yet
// adds it to unibox from the repository.
type Env struct {
	Name        string    `json:"name" yaml:"name"`
	Repo        string    `json:"repo" yaml:"repo"`
	File        string    `json:"file" yaml:"file"`
	Description string    `json:"description" yaml:"description"`
	UpdatedAt   time.Time `json:"updated_at" yaml:"updated_at"`
}

// EnvFile is an sbxenv file found in an env repository.
type EnvFile struct {
	File string `json:"file"` // path in the repository
	Name string `json:"name"` // the name: it gives
}

// EnvFinder lists the sbxenv files of an env repository. Implemented by
// the envrepo adapter.
type EnvFinder interface {
	Find(ctx context.Context, repo string) ([]EnvFile, error)
}

func (s *Service) SetEnvFinder(f EnvFinder) { s.finder = f }

func (s *Service) Envs(ctx context.Context) ([]Env, error) { return s.store.ListEnvs(ctx) }

func (s *Service) Env(ctx context.Context, name string) (Env, error) {
	return s.store.GetEnv(ctx, name)
}

// FindEnvs lists the envs an env repository offers, for the person to
// pick one.
func (s *Service) FindEnvs(ctx context.Context, repo string) ([]EnvFile, error) {
	repo = strings.TrimSpace(repo)
	if repo == "" {
		return nil, fmt.Errorf("an env repository needs its git URL: %w", core.ErrInvalid)
	}
	if s.finder == nil {
		return nil, fmt.Errorf("no env finder: %w", core.ErrInvalid)
	}
	return s.finder.Find(ctx, repo)
}

// SaveEnv creates or replaces an env.
func (s *Service) SaveEnv(ctx context.Context, e Env) (Env, error) {
	e.Name, e.Repo, e.File = strings.TrimSpace(e.Name), strings.TrimSpace(e.Repo), strings.TrimSpace(e.File)
	switch {
	case !nameRE.MatchString(e.Name):
		return e, fmt.Errorf("env name %q: lower case letters, digits and dashes: %w", e.Name, core.ErrInvalid)
	case e.Repo == "":
		return e, fmt.Errorf("env %s needs its repository: %w", e.Name, core.ErrInvalid)
	case !strings.HasSuffix(e.File, ".sbxenv.yaml") || path.IsAbs(e.File) || strings.HasPrefix(path.Clean(e.File), ".."):
		return e, fmt.Errorf("env %s: %q is not an sbxenv file in the repository: %w", e.Name, e.File, core.ErrInvalid)
	}
	return e, s.changed(ctx, func(ctx context.Context) error { return s.store.UpsertEnv(ctx, e) })
}

// RemoveEnv forgets an env. unibox keeps it on the workers that added it.
func (s *Service) RemoveEnv(ctx context.Context, name string) error {
	return s.changed(ctx, func(ctx context.Context) error { return s.store.DeleteEnv(ctx, name) })
}

func (s *Service) changed(ctx context.Context, fn func(ctx context.Context) error) error {
	return core.Commit(ctx, s.tx, s.pub, func(ctx context.Context) error {
		core.OutboxFrom(ctx).Publish(core.LiveEvent{Kind: core.LiveConfigUpdated})
		return fn(ctx)
	})
}
