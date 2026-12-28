// Package config holds what a person tunes at run time: the control
// plane's settings, the personas, and what uniflow itself tells agents.
package config

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/bitbyone/uniflow/internal/server/core"
)

// Persona is who an agent is and what runs it; what it is told are blocks
// (ADR 0028).
type Persona struct {
	Name        string `json:"name" yaml:"name"`
	DisplayName string `json:"display_name" yaml:"display_name"`
	// Face is its picture in the web UI and in Slack, one of Faces or one
	// the person uploaded; without one, both show Icon, a Slack emoji.
	Icon string `json:"icon" yaml:"icon"`
	Face string `json:"face" yaml:"face"`
	// Description is what it is for, in one line of at most
	// MaxDescription characters: teams list it, and so does Slack.
	Description string `json:"description" yaml:"description"`
	// Company makes it a company agent, which works in rooms and in no
	// project (ADR 0029). It stays what it was made as.
	Company   bool      `json:"company" yaml:"company"`
	Agent     string    `json:"agent" yaml:"agent"`
	Model     string    `json:"model" yaml:"model"`
	Effort    string    `json:"effort" yaml:"effort"`
	UpdatedAt time.Time `json:"updated_at" yaml:"updated_at"`
}

type Store interface {
	ListPersonas(ctx context.Context) ([]Persona, error)
	GetPersona(ctx context.Context, name string) (Persona, error)
	UpsertPersona(ctx context.Context, p Persona) error
	// The uploaded faces; one kept already stays as it is.
	PutFace(ctx context.Context, hash string, png []byte) error
	GetFace(ctx context.Context, hash string) ([]byte, error)
	ListFaces(ctx context.Context) ([]string, error)
	// DeleteFace leaves the personas that have it without a face.
	DeleteFace(ctx context.Context, hash string) error
	GetSettings(ctx context.Context) (Settings, error)
	SaveSettings(ctx context.Context, s Settings) error
	// The texts the person changed; the others are as uniflow brings them.
	ListTexts(ctx context.Context) ([]ChangedText, error)
	PutText(ctx context.Context, key TextKey, text string) error
	DeleteText(ctx context.Context, key TextKey) error
	ListApprovers(ctx context.Context) ([]Approver, error)
	SetApprovers(ctx context.Context, as []Approver) error
	ListSlackApps(ctx context.Context) ([]SlackApp, error)
	PutSlackApp(ctx context.Context, a SlackApp) error
	DeleteSlackApp(ctx context.Context, persona string) error
}

type Service struct {
	store Store
	tx    core.TxRunner
	pub   core.Publisher

	appsMu sync.Mutex
	apps   SlackApps
}

func NewService(store Store, tx core.TxRunner, pub core.Publisher) *Service {
	return &Service{store: store, tx: tx, pub: pub}
}

func (s *Service) Personas(ctx context.Context) ([]Persona, error) { return s.store.ListPersonas(ctx) }

func (s *Service) Persona(ctx context.Context, name string) (Persona, error) {
	return s.store.GetPersona(ctx, name)
}

// MaxDescription is how much of a description Slack shows of an app.
const MaxDescription = 140

var nameRE = regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`)

// SavePersona creates or replaces a persona.
func (s *Service) SavePersona(ctx context.Context, p Persona) (Persona, error) {
	p.Name = strings.TrimSpace(p.Name)
	if !nameRE.MatchString(p.Name) {
		return p, fmt.Errorf("persona name %q: lower case letters, digits and dashes: %w", p.Name, core.ErrInvalid)
	}
	if p.Agent == "" {
		return p, fmt.Errorf("persona %s needs an agent: %w", p.Name, core.ErrInvalid)
	}
	p.Description = strings.Join(strings.Fields(p.Description), " ")
	if n := utf8.RuneCountInString(p.Description); n > MaxDescription {
		return p, fmt.Errorf("the description of persona %s has %d characters, and may have %d: %w", p.Name, n, MaxDescription, core.ErrInvalid)
	}
	if err := s.checkFace(ctx, p.Face); err != nil {
		return p, fmt.Errorf("persona %s: %w", p.Name, err)
	}
	if p.DisplayName == "" {
		p.DisplayName = p.Name
	}
	err := core.Commit(ctx, s.tx, s.pub, func(ctx context.Context) error {
		was, err := s.store.GetPersona(ctx, p.Name)
		if err != nil && !errors.Is(err, core.ErrNotFound) {
			return err
		}
		if err == nil && was.Company != p.Company {
			return fmt.Errorf("persona %s stays what it was made as: make another for the other kind: %w", p.Name, core.ErrConflict)
		}
		if err := s.store.UpsertPersona(ctx, p); err != nil {
			return err
		}
		core.OutboxFrom(ctx).Publish(core.LiveEvent{Kind: core.LiveConfigUpdated})
		return nil
	})
	return p, err
}

// IsCompany reports whether a persona is a company agent.
func (s *Service) IsCompany(ctx context.Context, name string) (bool, error) {
	p, err := s.store.GetPersona(ctx, name)
	return p.Company, err
}

// DisplayNames are the names people see, by the personas' own.
func (s *Service) DisplayNames(ctx context.Context) (map[string]string, error) {
	ps, err := s.store.ListPersonas(ctx)
	names := make(map[string]string, len(ps))
	for _, p := range ps {
		names[p.Name] = p.DisplayName
	}
	return names, err
}

// EnsureDefaults seeds the default persona when there is none yet, and
// says whether it did; from then on it is configuration like any other.
func (s *Service) EnsureDefaults(ctx context.Context) (bool, error) {
	ps, err := s.store.ListPersonas(ctx)
	if err != nil || len(ps) > 0 {
		return false, err
	}
	_, err = s.SavePersona(ctx, DefaultPersona())
	return err == nil, err
}
