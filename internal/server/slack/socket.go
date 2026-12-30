package slack

import (
	"context"

	"github.com/slack-go/slack"
	"github.com/slack-go/slack/slackevents"
	"github.com/slack-go/slack/socketmode"

	"github.com/bitbyone/uniflow/internal/server/core"
)

// Subscriber gives a stream of live events. Implemented by bus.
type Subscriber interface {
	Subscribe() (<-chan core.LiveEvent, func())
}

// webAPI is Slack's.
const webAPI = "https://slack.com/api/"

// Connect is the Dial of the real Slack.
func Connect(appToken, botToken string) (API, *socketmode.Client) {
	api := slack.New(botToken, slack.OptionAppLevelToken(appToken))
	return api, socketmode.New(api)
}

// Manage is the Manager of the real Slack, for a person's token.
func Manage(token string) Manager { return Manager{Token: token, URL: webAPI} }

// Run mirrors live events to Slack and takes what Slack sends over Socket
// Mode, until ctx ends.
func (a *Adapter) Run(ctx context.Context, sm *socketmode.Client, events Subscriber) {
	ch, done := events.Subscribe()
	go func() {
		defer done()
		for {
			select {
			case <-ctx.Done():
				return
			case e, ok := <-ch:
				if !ok {
					return
				}
				if err := a.Sync(ctx, e); err != nil {
					a.log.Warn("slack sync", "kind", e.Kind, "thread", e.ThreadID, "err", err)
				}
			}
		}
	}()
	a.mu.Lock()
	a.running = ctx
	a.mu.Unlock()
	apps, err := a.personas.SlackAppList(ctx)
	if err != nil {
		a.log.Error("read the personas' Slack apps", "err", err)
	}
	for _, app := range apps {
		a.serve(app)
	}
	a.hear(ctx, sm)
}

// hear takes what Slack sends an app, until ctx ends.
func (a *Adapter) hear(ctx context.Context, sm *socketmode.Client) {
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case evt := <-sm.Events:
				a.incoming(ctx, sm, evt)
			}
		}
	}()
	if err := sm.RunContext(ctx); ctx.Err() == nil {
		a.log.Error("slack socket mode", "err", err)
	}
}

func (a *Adapter) incoming(ctx context.Context, sm *socketmode.Client, evt socketmode.Event) {
	switch evt.Type {
	case socketmode.EventTypeConnected:
		a.log.Info("slack connected")
	case socketmode.EventTypeEventsAPI:
		_ = sm.Ack(*evt.Request)
		ev, ok := evt.Data.(slackevents.EventsAPIEvent)
		if !ok {
			return
		}
		if r, ok := ev.InnerEvent.Data.(*slackevents.ReactionAddedEvent); ok {
			if err := a.HandleReaction(ctx, r.Item.Channel, r.Item.Timestamp, r.Reaction, r.User); err != nil {
				a.log.Warn("slack reaction", "channel", r.Item.Channel, "err", err)
			}
			return
		}
		msg, ok := ev.InnerEvent.Data.(*slackevents.MessageEvent)
		if !ok || msg.BotID != "" || (msg.SubType != "" && msg.SubType != slack.MsgSubTypeFileShare) {
			return // ours, a bot's, or an edit
		}
		in := Incoming{Channel: msg.Channel, User: msg.User, Text: msg.Text, TS: msg.TimeStamp, ThreadTS: msg.ThreadTimeStamp}
		if msg.Message != nil {
			in.Files = msg.Message.Files
		}
		if err := a.HandleMessage(ctx, in); err != nil {
			a.log.Warn("slack message", "channel", in.Channel, "err", err)
		}
	case socketmode.EventTypeInteractive:
		_ = sm.Ack(*evt.Request)
		cb, ok := evt.Data.(slack.InteractionCallback)
		if !ok || cb.Type != slack.InteractionTypeBlockActions {
			return
		}
		for _, act := range cb.ActionCallback.BlockActions {
			if err := a.HandleAction(ctx, act.ActionID, act.Value, cb.User.ID); err != nil {
				a.log.Warn("slack action", "action", act.ActionID, "err", err)
			}
		}
	}
}
