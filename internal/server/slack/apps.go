package slack

import (
	"context"
	"embed"
	"fmt"
	"strings"

	"github.com/slack-go/slack/socketmode"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/config"
)

// The personas' own Slack apps (ADR 0033). uniflow's app hears for them
// all; theirs are who is mentioned and who posts.

// icons are the faces uniflow brings, as big as Slack wants an app's.
//
//go:embed icons
var icons embed.FS

// Personas is what the adapter needs of them. Implemented by config.
type Personas interface {
	Persona(ctx context.Context, name string) (config.Persona, error)
	FacePNG(ctx context.Context, face string) ([]byte, error)
	SlackAppList(ctx context.Context) ([]config.SlackApp, error)
	KeepSlackApp(ctx context.Context, a config.SlackApp) error
	ForgetSlackApp(ctx context.Context, persona string) error
}

// Dial makes the client of an app, and its Socket Mode connection.
type Dial func(appToken, botToken string) (API, *socketmode.Client)

// dialed is a persona's app at work.
type dialed struct {
	config.SlackApp
	api  API
	stop context.CancelFunc
}

// MakeApp gives a persona an app of its own: makes it, gives it the
// persona's picture, installs it and brings it to the persona's channels.
// What was done is kept at once, so that another try goes on from there.
func (a *Adapter) MakeApp(ctx context.Context, persona string) error {
	a.making.Lock()
	defer a.making.Unlock()
	p, err := a.personas.Persona(ctx, persona)
	if err != nil {
		return err
	}
	if a.manager.Token == "" {
		return fmt.Errorf("there is no user token to make apps with: give uniflow one in Settings: %w", core.ErrConflict)
	}
	app, err := a.kept(ctx, persona)
	if err != nil {
		return err
	}
	if app.AppID == "" {
		manifest, err := appManifest(p.DisplayName, p.Description)
		if err != nil {
			return err
		}
		m, err := a.manager.create(ctx, manifest)
		if err != nil {
			return refused(err)
		}
		app = config.SlackApp{Persona: persona, AppID: m.AppID, AppToken: m.AppToken, Name: p.DisplayName}
		if err := a.personas.KeepSlackApp(ctx, app); err != nil {
			return err
		}
	}
	if err := a.giveFace(ctx, &app, p); err != nil {
		return err
	}
	if !app.Installed() {
		if app.BotToken, err = a.manager.install(ctx, app.AppID); err != nil {
			return refused(err)
		}
		api, _ := a.dial(app.AppToken, app.BotToken)
		me, err := api.AuthTestContext(ctx)
		if err != nil {
			return fmt.Errorf("ask Slack who %s is: %w", p.DisplayName, err)
		}
		app.BotUser = me.UserID
		if err := a.personas.KeepSlackApp(ctx, app); err != nil {
			return err
		}
	}
	a.serve(app)
	return a.bring(ctx, app)
}

// RemoveApp deletes a persona's app from Slack.
func (a *Adapter) RemoveApp(ctx context.Context, persona string) error {
	a.making.Lock()
	defer a.making.Unlock()
	app, err := a.kept(ctx, persona)
	if err != nil || app.AppID == "" {
		return err
	}
	if err := a.manager.remove(ctx, app.AppID); err != nil && !refusedWith(err, "app_not_found") && !refusedWith(err, "invalid_app_id") {
		return refused(err)
	}
	a.mu.Lock()
	if was, ok := a.apps[persona]; ok {
		was.stop()
		delete(a.apps, persona)
	}
	a.mu.Unlock()
	return a.personas.ForgetSlackApp(ctx, persona)
}

// followPersonas gives the apps the names and the pictures their personas
// have now.
func (a *Adapter) followPersonas(ctx context.Context) error {
	if a.manager.Token == "" {
		return nil
	}
	// One being made is given them there, and says so when it is done; the
	// thread's messages do not wait for it.
	if !a.making.TryLock() {
		return nil
	}
	defer a.making.Unlock()
	apps, err := a.personas.SlackAppList(ctx)
	if err != nil {
		return err
	}
	for _, app := range apps {
		p, err := a.personas.Persona(ctx, app.Persona)
		if err != nil {
			return err
		}
		if app.Name != p.DisplayName {
			manifest, err := appManifest(p.DisplayName, p.Description)
			if err != nil {
				return err
			}
			if err := a.manager.update(ctx, app.AppID, manifest); err != nil {
				return err
			}
			app.Name = p.DisplayName
			if err := a.personas.KeepSlackApp(ctx, app); err != nil {
				return err
			}
		}
		if err := a.giveFace(ctx, &app, p); err != nil {
			return err
		}
	}
	return nil
}

// giveFace sets an app's picture to the persona's, when it is another. One
// without a face keeps the picture Slack gave it.
func (a *Adapter) giveFace(ctx context.Context, app *config.SlackApp, p config.Persona) error {
	if p.Face == "" || app.Face == p.Face {
		return nil
	}
	var png []byte
	var err error
	if config.OwnFace(p.Face) {
		png, err = a.personas.FacePNG(ctx, p.Face)
	} else {
		png, err = icons.ReadFile("icons/" + p.Face + ".png")
	}
	if err != nil {
		return err
	}
	if err := a.manager.setIcon(ctx, app.AppID, png); err != nil {
		return refused(err)
	}
	app.Face = p.Face
	return a.personas.KeepSlackApp(ctx, *app)
}

func (a *Adapter) kept(ctx context.Context, persona string) (config.SlackApp, error) {
	apps, err := a.personas.SlackAppList(ctx)
	for _, app := range apps {
		if app.Persona == persona {
			return app, err
		}
	}
	return config.SlackApp{}, err
}

// serve puts an app to work: it posts for its persona from now on and,
// once uniflow is connected, its clicks are heard.
func (a *Adapter) serve(app config.SlackApp) {
	if !app.Installed() {
		return
	}
	api, sm := a.dial(app.AppToken, app.BotToken)
	a.mu.Lock()
	defer a.mu.Unlock()
	if was, ok := a.apps[app.Persona]; ok {
		was.stop()
	}
	d := &dialed{SlackApp: app, api: api, stop: func() {}}
	if a.running != nil && sm != nil {
		ctx, cancel := context.WithCancel(a.running)
		d.stop = cancel
		go a.hear(ctx, sm)
	}
	a.apps[app.Persona] = d
}

// bring invites an app into the channels its persona works in, where it is
// then offered after an @.
func (a *Adapter) bring(ctx context.Context, app config.SlackApp) error {
	ps, err := a.projects.List(ctx)
	if err != nil {
		return err
	}
	var failed []string
	for _, p := range ps {
		if p.SlackChannel == "" || !p.Member(app.Persona) {
			continue
		}
		if err := a.inviteApp(ctx, p.SlackChannel, app.BotUser); err != nil {
			failed = append(failed, fmt.Sprintf("%s (%v)", p.Name, err))
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("the app is there, but not in the channel of %s: write /invite @%s there: %w", strings.Join(failed, ", "), app.Name, core.ErrConflict)
	}
	return nil
}

func (a *Adapter) inviteApp(ctx context.Context, channel, user string) error {
	_, err := a.api.InviteUsersToConversationContext(ctx, channel, user)
	if err != nil && strings.Contains(err.Error(), "already_in_channel") {
		return nil
	}
	return err
}

// app is a persona's own app at work, nil when it has none.
func (a *Adapter) app(persona string) *dialed {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.apps[persona]
}

// asItself posts as a persona's own app, and reports whether it did: what
// Slack refuses it, uniflow's app does in its place. One that is not in
// the channel yet is invited first.
func (a *Adapter) asItself(ctx context.Context, persona, channel string, post func(api API) error) bool {
	d := a.app(persona)
	if d == nil {
		return false
	}
	err := post(d.api)
	if err != nil && (strings.Contains(err.Error(), "not_in_channel") || strings.Contains(err.Error(), "channel_not_found")) {
		if err = a.inviteApp(ctx, channel, d.BotUser); err == nil {
			err = post(d.api)
		}
	}
	if err != nil {
		a.log.Warn("a persona's own Slack app cannot post", "persona", persona, "channel", channel, "err", err)
	}
	return err == nil
}

// addressed puts the names of personas in place of the mentions of their
// apps. The first of the project's members mentioned is who the message is
// for, as if it started by naming it.
func (a *Adapter) addressed(text string, member func(persona string) bool) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	first, at := "", len(text)
	for name, d := range a.apps {
		if i := strings.Index(text, "<@"+d.BotUser+">"); i >= 0 && i < at && member(name) {
			first, at = name, i
		}
	}
	if first == "" {
		return a.unmentioned(text)
	}
	mention := "<@" + a.apps[first].BotUser + ">"
	if rest, ok := strings.CutPrefix(strings.TrimSpace(text), mention); ok {
		return "@" + first + " " + cmpOr(strings.TrimSpace(strings.TrimLeft(a.unmentioned(rest), " ,:")), "Hello")
	}
	return "@" + first + " " + a.unmentioned(text)
}

func (a *Adapter) unmentioned(text string) string {
	for _, d := range a.apps {
		text = strings.ReplaceAll(text, "<@"+d.BotUser+">", d.Name)
	}
	return text
}

// refused makes Slack's refusal one the person is told, not a failure of
// uniflow's.
func refused(err error) error { return fmt.Errorf("%w: %w", err, core.ErrConflict) }
