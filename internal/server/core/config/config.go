// Package config holds what a person tunes at run time: the control
// plane's settings, the personas, and what uniflow itself tells agents.
package config

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"text/template"
	"time"

	"github.com/bitbyone/uniflow/internal/server/core"
)

// Persona is how an agent is set up: what it is told and what runs it.
type Persona struct {
	Name           string    `json:"name" yaml:"name"`
	DisplayName    string    `json:"display_name" yaml:"display_name"`
	Icon           string    `json:"icon" yaml:"icon"`
	Description    string    `json:"description" yaml:"description"`
	PromptTemplate string    `json:"prompt_template" yaml:"prompt_template"`
	Agent          string    `json:"agent" yaml:"agent"`
	Model          string    `json:"model" yaml:"model"`
	Effort         string    `json:"effort" yaml:"effort"`
	UpdatedAt      time.Time `json:"updated_at" yaml:"updated_at"`
}

type Store interface {
	ListPersonas(ctx context.Context) ([]Persona, error)
	GetPersona(ctx context.Context, name string) (Persona, error)
	UpsertPersona(ctx context.Context, p Persona) error
	GetSettings(ctx context.Context) (Settings, error)
	SaveSettings(ctx context.Context, s Settings) error
	// The texts the person changed; the others are as uniflow brings them.
	ListTexts(ctx context.Context) ([]ChangedText, error)
	PutText(ctx context.Context, key TextKey, text string) error
	DeleteText(ctx context.Context, key TextKey) error
}

type Service struct {
	store Store
	tx    core.TxRunner
	pub   core.Publisher
}

func NewService(store Store, tx core.TxRunner, pub core.Publisher) *Service {
	return &Service{store: store, tx: tx, pub: pub}
}

func (s *Service) Personas(ctx context.Context) ([]Persona, error) { return s.store.ListPersonas(ctx) }

func (s *Service) Persona(ctx context.Context, name string) (Persona, error) {
	return s.store.GetPersona(ctx, name)
}

var nameRE = regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`)

// SavePersona creates or replaces a persona, once its template parses.
func (s *Service) SavePersona(ctx context.Context, p Persona) (Persona, error) {
	p.Name = strings.TrimSpace(p.Name)
	if !nameRE.MatchString(p.Name) {
		return p, fmt.Errorf("persona name %q: lower case letters, digits and dashes: %w", p.Name, core.ErrInvalid)
	}
	if p.Agent == "" {
		return p, fmt.Errorf("persona %s needs an agent: %w", p.Name, core.ErrInvalid)
	}
	if _, err := template.New(p.Name).Parse(p.PromptTemplate); err != nil {
		return p, fmt.Errorf("persona %s template: %w: %w", p.Name, err, core.ErrInvalid)
	}
	if p.DisplayName == "" {
		p.DisplayName = p.Name
	}
	err := core.Commit(ctx, s.tx, s.pub, func(ctx context.Context) error {
		if err := s.store.UpsertPersona(ctx, p); err != nil {
			return err
		}
		core.OutboxFrom(ctx).Publish(core.LiveEvent{Kind: core.LiveConfigUpdated})
		return nil
	})
	return p, err
}

// EnsureDefaults seeds the default persona when there is none yet; from
// then on it is configuration like any other.
func (s *Service) EnsureDefaults(ctx context.Context) error {
	ps, err := s.store.ListPersonas(ctx)
	if err != nil || len(ps) > 0 {
		return err
	}
	_, err = s.SavePersona(ctx, DefaultPersona())
	return err
}
