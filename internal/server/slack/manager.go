package slack

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Manager makes, changes and installs Slack apps on behalf of uniflow's,
// which Slack calls a manager app. Its token is the person's, with the
// user scopes of manifest.yaml.
type Manager struct {
	Token string
	// URL is Slack's Web API; tests have their own.
	URL string
}

// made is an app Slack has just made.
type made struct {
	AppID    string `json:"app_id"`
	AppToken string `json:"app_token"`
}

// appManifest is that of a persona's app. It hears nothing: uniflow's own
// is in every channel and hears for all. Socket Mode brings the clicks on
// its buttons.
func appManifest(name, about string) (string, error) {
	if about = strings.TrimSpace(about); about == "" {
		about = "An agent of uniflow"
	}
	b, err := json.Marshal(map[string]any{
		"display_information": map[string]any{"name": cut(name, 35), "description": cut(about, 140)},
		"features":            map[string]any{"bot_user": map[string]any{"display_name": cut(name, 80), "always_online": true}},
		"oauth_config":        map[string]any{"scopes": map[string]any{"bot": []string{"chat:write", "files:write"}}},
		"settings": map[string]any{
			"interactivity": map[string]any{"is_enabled": true}, "socket_mode_enabled": true,
			"org_deploy_enabled": false, "token_rotation_enabled": false,
		},
	})
	return string(b), err
}

func (m Manager) create(ctx context.Context, manifest string) (made, error) {
	var out made
	err := m.call(ctx, "apps.manifest.create", url.Values{"manifest": {manifest}, "generate_app_token": {"true"}}, &out)
	return out, err
}

func (m Manager) update(ctx context.Context, appID, manifest string) error {
	return m.call(ctx, "apps.manifest.update", url.Values{"app_id": {appID}, "manifest": {manifest}}, nil)
}

func (m Manager) remove(ctx context.Context, appID string) error {
	return m.call(ctx, "apps.manifest.delete", url.Values{"app_id": {appID}}, nil)
}

// install returns the app's bot token.
func (m Manager) install(ctx context.Context, appID string) (string, error) {
	var out struct {
		Tokens struct {
			Bot string `json:"bot_access_token"`
		} `json:"api_access_tokens"`
	}
	err := m.call(ctx, "apps.managedInstall", url.Values{"app_id": {appID}}, &out)
	if err == nil && out.Tokens.Bot == "" {
		err = errors.New("apps.managedInstall: Slack gave no bot token")
	}
	return out.Tokens.Bot, err
}

// setIcon gives an app its picture, a square PNG of 512 pixels.
func (m Manager) setIcon(ctx context.Context, appID string, png []byte) error {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	_ = w.WriteField("app_id", appID)
	f, err := w.CreateFormFile("file", "icon.png")
	if err != nil {
		return err
	}
	_, _ = f.Write(png)
	if err := w.Close(); err != nil {
		return err
	}
	return m.send(ctx, "apps.icon.set", w.FormDataContentType(), &body, nil)
}

func (m Manager) call(ctx context.Context, method string, args url.Values, out any) error {
	return m.send(ctx, method, "application/x-www-form-urlencoded", strings.NewReader(args.Encode()), out)
}

func (m Manager) send(ctx context.Context, method, contentType string, body io.Reader, out any) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.URL+method, body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Authorization", "Bearer "+m.Token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("%s: %w", method, err)
	}
	defer func() { _ = res.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("%s: %w", method, err)
	}
	var said struct {
		OK     bool   `json:"ok"`
		Error  string `json:"error"`
		Needed string `json:"needed"`
		Errors []struct {
			Message string `json:"message"`
			Pointer string `json:"pointer"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(data, &said); err != nil {
		return fmt.Errorf("%s: Slack answered %s", method, res.Status)
	}
	if !said.OK {
		e := &refusal{method: method, code: said.Error, more: said.Needed}
		for _, x := range said.Errors {
			e.more = strings.TrimSpace(e.more + " " + x.Pointer + " " + x.Message)
		}
		return e
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(data, out)
}

// refusal is Slack saying no to the manager.
type refusal struct{ method, code, more string }

// meanings are those of the refusals the person can do something about.
var meanings = map[string]string{
	"missing_scope":                 "the token lacks a scope: add it under User Token Scopes of the uniflow app, install the app again and copy the new token",
	"invalid_auth":                  "the token is not valid: copy the User OAuth Token of the uniflow app again",
	"token_revoked":                 "the token was revoked: install the uniflow app again and copy its User OAuth Token",
	"not_allowed_token_type":        "this is another kind of token: it has to be the User OAuth Token, xoxp-…",
	"invalid_manager_app":           "Slack does not let the uniflow app make others: its workspace has no support for it, or the app lacks app_configurations:write",
	"manager_app_not_eligible":      "Slack does not let the uniflow app install others",
	"service_limits_exceeded":       "the workspace has as many apps as its plan allows",
	"managed_app_limit_reached":     "the uniflow app has made as many as it may",
	"app_approval_request_eligible": "an admin of the workspace has to approve the app",
	"admin_approval_required":       "an admin of the workspace has to approve the app",
}

func (e *refusal) Error() string {
	s := "Slack refused " + e.method + " (" + e.code + ")"
	if m := meanings[e.code]; m != "" {
		s += ": " + m
	}
	if e.more != "" {
		s += " [" + e.more + "]"
	}
	return s
}

func refusedWith(err error, code string) bool {
	var r *refusal
	return errors.As(err, &r) && r.code == code
}
