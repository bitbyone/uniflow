package config

import (
	"context"
	"fmt"

	"github.com/bitbyone/uniflow/internal/server/core"
)

// SlackApp is a Slack app of a persona's own (ADR 0033): it is mentioned
// there by its name, and posts as itself.
type SlackApp struct {
	Persona string `json:"persona"`
	AppID   string `json:"app_id"`
	// AppToken opens its Socket Mode connection, BotToken posts.
	AppToken string `json:"-"`
	BotToken string `json:"-"`
	// BotUser is who it is in Slack, "" until it is installed.
	BotUser string `json:"bot_user"`
	// Name and Face are the persona's as Slack was last given them.
	Name string `json:"name"`
	Face string `json:"face"`
}

// Installed reports whether it is there to be talked to.
func (a SlackApp) Installed() bool { return a.BotToken != "" && a.BotUser != "" }

// SlackApps makes the personas' apps. Implemented by the slack adapter,
// while uniflow is connected.
type SlackApps interface {
	MakeApp(ctx context.Context, persona string) error
	RemoveApp(ctx context.Context, persona string) error
}

// SetSlackApps connects Slack, or disconnects it with nil.
func (s *Service) SetSlackApps(a SlackApps) {
	s.appsMu.Lock()
	defer s.appsMu.Unlock()
	s.apps = a
}

func (s *Service) slackApps() (SlackApps, error) {
	s.appsMu.Lock()
	defer s.appsMu.Unlock()
	if s.apps == nil {
		return nil, fmt.Errorf("uniflow is not connected to Slack: %w", core.ErrConflict)
	}
	return s.apps, nil
}

// SlackAppList are the apps there are.
func (s *Service) SlackAppList(ctx context.Context) ([]SlackApp, error) {
	return s.store.ListSlackApps(ctx)
}

// GiveSlackApp gives a persona an app of its own, or goes on where that
// failed before.
func (s *Service) GiveSlackApp(ctx context.Context, persona string) error {
	if _, err := s.store.GetPersona(ctx, persona); err != nil {
		return err
	}
	apps, err := s.slackApps()
	if err != nil {
		return err
	}
	return apps.MakeApp(ctx, persona)
}

// TakeSlackApp deletes a persona's app; it speaks through uniflow's again.
func (s *Service) TakeSlackApp(ctx context.Context, persona string) error {
	apps, err := s.slackApps()
	if err != nil {
		return err
	}
	return apps.RemoveApp(ctx, persona)
}

// KeepSlackApp keeps what became of an app.
func (s *Service) KeepSlackApp(ctx context.Context, a SlackApp) error {
	return s.changeApps(ctx, func(ctx context.Context) error { return s.store.PutSlackApp(ctx, a) })
}

// ForgetSlackApp forgets one that is gone.
func (s *Service) ForgetSlackApp(ctx context.Context, persona string) error {
	return s.changeApps(ctx, func(ctx context.Context) error { return s.store.DeleteSlackApp(ctx, persona) })
}

func (s *Service) changeApps(ctx context.Context, f func(ctx context.Context) error) error {
	return core.Commit(ctx, s.tx, s.pub, func(ctx context.Context) error {
		core.OutboxFrom(ctx).Publish(core.LiveEvent{Kind: core.LiveConfigUpdated})
		return f(ctx)
	})
}
