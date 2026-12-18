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

// Connect makes the Slack client for an app-level and a bot token.
func Connect(appToken, botToken string) (*slack.Client, *socketmode.Client) {
	api := slack.New(botToken, slack.OptionAppLevelToken(appToken))
	return api, socketmode.New(api)
}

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
					a.log.Warn("slack sync", "kind", e.Kind, "task", e.TaskID, "err", err)
				}
			}
		}
	}()
	go func() {
		for evt := range sm.Events {
			a.incoming(ctx, sm, evt)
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
		msg, ok := ev.InnerEvent.Data.(*slackevents.MessageEvent)
		if !ok || msg.BotID != "" || msg.SubType != "" {
			return // ours, a bot's, or an edit
		}
		in := Incoming{Channel: msg.Channel, User: msg.User, Text: msg.Text, TS: msg.TimeStamp, ThreadTS: msg.ThreadTimeStamp}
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
