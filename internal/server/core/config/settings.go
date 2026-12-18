package config

import (
	"context"
	"strings"

	"github.com/bitbyone/uniflow/internal/server/core"
)

// Settings are the control plane's, as set in the web UI.
type Settings struct {
	Slack    Slack  `json:"slack" yaml:"slack"`
	KrokiURL string `json:"kroki_url" yaml:"kroki_url"`
}

type Slack struct {
	Enabled  bool   `json:"enabled" yaml:"enabled"`
	AppToken string `json:"-" yaml:"app_token"`
	BotToken string `json:"-" yaml:"bot_token"`
}

// Ready reports whether Slack can be connected.
func (s Slack) Ready() bool { return s.Enabled && s.AppToken != "" && s.BotToken != "" }

// SettingsView is Settings as the web UI sees them: tokens are never sent
// back, only whether they are set.
type SettingsView struct {
	Slack struct {
		Enabled     bool `json:"enabled"`
		AppTokenSet bool `json:"app_token_set"`
		BotTokenSet bool `json:"bot_token_set"`
	} `json:"slack"`
	KrokiURL string `json:"kroki_url"`
}

func (s Settings) View() SettingsView {
	var v SettingsView
	v.Slack.Enabled, v.Slack.AppTokenSet, v.Slack.BotTokenSet = s.Slack.Enabled, s.Slack.AppToken != "", s.Slack.BotToken != ""
	v.KrokiURL = s.KrokiURL
	return v
}

// SettingsChange is what the web UI sends; a token left empty stays as it is.
type SettingsChange struct {
	Slack struct {
		Enabled  bool   `json:"enabled"`
		AppToken string `json:"app_token"`
		BotToken string `json:"bot_token"`
	} `json:"slack"`
	KrokiURL string `json:"kroki_url"`
}

func (s *Service) Settings(ctx context.Context) (Settings, error) { return s.store.GetSettings(ctx) }

// ChangeSettings applies a change from the web UI. Those who act on
// settings hear of it as config.updated.
func (s *Service) ChangeSettings(ctx context.Context, c SettingsChange) (Settings, error) {
	var out Settings
	err := core.Commit(ctx, s.tx, s.pub, func(ctx context.Context) error {
		cur, err := s.store.GetSettings(ctx)
		if err != nil {
			return err
		}
		cur.Slack.Enabled = c.Slack.Enabled
		if t := strings.TrimSpace(c.Slack.AppToken); t != "" {
			cur.Slack.AppToken = t
		}
		if t := strings.TrimSpace(c.Slack.BotToken); t != "" {
			cur.Slack.BotToken = t
		}
		cur.KrokiURL = strings.TrimRight(strings.TrimSpace(c.KrokiURL), "/")
		out = cur
		core.OutboxFrom(ctx).Publish(core.LiveEvent{Kind: core.LiveConfigUpdated})
		return s.store.SaveSettings(ctx, cur)
	})
	return out, err
}
