package config

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/bitbyone/uniflow/internal/server/core"
)

// Settings are the control plane's, as set in the web UI.
type Settings struct {
	Slack    Slack  `json:"slack" yaml:"slack"`
	KrokiURL string `json:"kroki_url" yaml:"kroki_url"`
	// PublicURL is where the internet reaches OwnFaces, for Slack to load
	// them; without it, Slack shows the emoji of who has one.
	PublicURL string `json:"public_url" yaml:"public_url"`
}

type Slack struct {
	Enabled  bool   `json:"enabled" yaml:"enabled"`
	AppToken string `json:"-" yaml:"app_token"`
	BotToken string `json:"-" yaml:"bot_token"`
	// UserToken is the person's, to make the personas' own apps with; they
	// have none without it.
	UserToken string `json:"-" yaml:"-"`
}

// Ready reports whether Slack can be connected.
func (s Slack) Ready() bool { return s.Enabled && s.AppToken != "" && s.BotToken != "" }

// SettingsView is Settings as the web UI sees them: tokens are never sent
// back, only whether they are set.
type SettingsView struct {
	Slack struct {
		Enabled      bool `json:"enabled"`
		AppTokenSet  bool `json:"app_token_set"`
		BotTokenSet  bool `json:"bot_token_set"`
		UserTokenSet bool `json:"user_token_set"`
	} `json:"slack"`
	KrokiURL  string `json:"kroki_url"`
	PublicURL string `json:"public_url"`
}

func (s Settings) View() SettingsView {
	var v SettingsView
	v.Slack.Enabled, v.Slack.AppTokenSet, v.Slack.BotTokenSet = s.Slack.Enabled, s.Slack.AppToken != "", s.Slack.BotToken != ""
	v.Slack.UserTokenSet = s.Slack.UserToken != ""
	v.KrokiURL, v.PublicURL = s.KrokiURL, s.PublicURL
	return v
}

// SettingsChange is what the web UI sends; a token left empty stays as it is.
type SettingsChange struct {
	Slack struct {
		Enabled   bool   `json:"enabled"`
		AppToken  string `json:"app_token"`
		BotToken  string `json:"bot_token"`
		UserToken string `json:"user_token"`
	} `json:"slack"`
	KrokiURL  string `json:"kroki_url"`
	PublicURL string `json:"public_url"`
}

func (s *Service) Settings(ctx context.Context) (Settings, error) { return s.store.GetSettings(ctx) }

// ChangeSettings applies a change from the web UI. Those who act on
// settings hear of it as config.updated.
func (s *Service) ChangeSettings(ctx context.Context, c SettingsChange) (Settings, error) {
	var out Settings
	public := strings.TrimRight(strings.TrimSpace(c.PublicURL), "/")
	if u, err := url.Parse(public); public != "" && (err != nil || u.Scheme != "https" || u.Host == "") {
		return out, fmt.Errorf("public address %q: it starts with https://: %w", public, core.ErrInvalid)
	}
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
		if t := strings.TrimSpace(c.Slack.UserToken); t != "" {
			cur.Slack.UserToken = t
		}
		cur.KrokiURL = strings.TrimRight(strings.TrimSpace(c.KrokiURL), "/")
		cur.PublicURL = public
		out = cur
		core.OutboxFrom(ctx).Publish(core.LiveEvent{Kind: core.LiveConfigUpdated})
		return s.store.SaveSettings(ctx, cur)
	})
	return out, err
}
