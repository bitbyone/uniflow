package slack

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/slack-go/slack"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/threads"
)

// How a thread stands is a reaction on what the person wrote. An agent at
// work is the workspace's own emoji where it has one, as only those may
// move (docs/slack), else a plain one.
const (
	reactQueued  = "eyes"
	reactMoving  = "uniflow-working"
	reactRunning = "gear"
	reactWaiting = "raising_hand"
	reactDone    = "white_check_mark"
	reactFailed  = "warning"
)

var (
	// underWay are gone from a message once the thread is about a later one.
	underWay = []string{reactQueued, reactMoving, reactRunning, reactWaiting}
	allReact = append(slices.Clone(underWay), reactDone, reactFailed)
	// endsThread are the person's own that end the thread.
	endsThread = []string{"x", "negative_squared_cross_mark", "heavy_multiplication_x", "octagonal_sign"}
)

func reactionOf(s threads.State) string {
	return map[threads.State]string{
		threads.StateQueued: reactQueued, threads.StateRunning: reactMoving, threads.StateWaitingHuman: reactWaiting,
		threads.StateDone: reactDone, threads.StateFailed: reactFailed,
	}[s]
}

// syncReactions shows how the thread stands on its first message, which the
// channel shows, and on the person's last one. Those before keep how they
// ended.
func (a *Adapter) syncReactions(ctx context.Context, threadID int64) error {
	t, ok, err := a.thread(ctx, threadID)
	if err != nil || !ok {
		return err
	}
	if err := a.dropStatus(ctx, t); err != nil {
		a.log.Warn("delete a status message", "thread", t.ID, "err", err)
	}
	ms, err := a.threads.Messages(ctx, threadID, 0)
	if err != nil {
		return err
	}
	p, err := a.projects.Get(ctx, t.ProjectID)
	if err != nil {
		return err
	}
	var on []string
	// In a room, a thread may have begun as people's own.
	if !p.Room {
		on = append(on, t.SlackThreadTS)
	}
	for _, m := range ms {
		if m.Author.Kind == threads.AuthorHuman && m.SlackTS != "" && !strings.HasPrefix(m.SlackTS, "file:") && !slices.Contains(on, m.SlackTS) {
			on = append(on, m.SlackTS)
		}
	}
	want := reactionOf(t.State)
	a.mu.Lock()
	if t.State.Active() {
		delete(a.crossed, t.ID)
	} else if a.crossed[t.ID] {
		want = "" // the person's cross says it
	}
	a.mu.Unlock()

	var errs []error
	for i, ts := range on {
		if i == len(on)-1 || ts == t.SlackThreadTS && !p.Room {
			errs = append(errs, a.react(ctx, t.SlackChannel, ts, want))
		} else if i == len(on)-2 {
			errs = append(errs, a.settle(ctx, t.SlackChannel, ts))
		}
	}
	return errors.Join(errs...)
}

// react leaves want as uniflow's one reaction on a message, "" for none.
func (a *Adapter) react(ctx context.Context, channel, ts, want string) error {
	was, known := a.reaction(channel, ts)
	if known && was == want {
		return nil
	}
	item := slack.NewRefToMessage(channel, ts)
	shown := want
	if want != "" {
		err := a.api.AddReactionContext(ctx, want, item)
		if want == reactMoving && slackSays(err, "invalid_name") {
			shown = reactRunning
			err = a.api.AddReactionContext(ctx, shown, item)
		}
		if err != nil && !slackSays(err, "already_reacted") {
			return err
		}
	}
	return a.unreact(ctx, item, want, allReact, shown)
}

// settle takes what is under way off a message.
func (a *Adapter) settle(ctx context.Context, channel, ts string) error {
	was, known := a.reaction(channel, ts)
	if known && (was == "" || !slices.Contains(underWay, was)) {
		return nil
	}
	return a.unreact(ctx, slack.NewRefToMessage(channel, ts), "", underWay)
}

// unreact takes uniflow's reactions among these off a message, but for those
// to keep, and remembers what it shows now.
func (a *Adapter) unreact(ctx context.Context, item slack.ItemRef, now string, these []string, keep ...string) error {
	if was, known := a.reaction(item.Channel, item.Timestamp); known && was != reactMoving {
		these = []string{was}
	} else if known {
		these = []string{reactMoving, reactRunning}
	}
	for _, name := range these {
		if name == "" || slices.Contains(keep, name) {
			continue
		}
		// Slack does not know a name the workspace has not.
		if err := a.api.RemoveReactionContext(ctx, name, item); err != nil && !slackSays(err, "no_reaction", "invalid_name") {
			return err
		}
	}
	a.mu.Lock()
	a.shown[item.Channel+"/"+item.Timestamp] = now
	a.mu.Unlock()
	return nil
}

// reaction is what uniflow last showed on a message, unless it was before it
// started.
func (a *Adapter) reaction(channel, ts string) (string, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	was, known := a.shown[channel+"/"+ts]
	return was, known
}

// dropStatus deletes the status message a thread has from before its state
// was a reaction.
func (a *Adapter) dropStatus(ctx context.Context, t threads.Thread) error {
	if t.SlackStatusTS == "" {
		return nil
	}
	if _, _, err := a.api.DeleteMessageContext(ctx, t.SlackChannel, t.SlackStatusTS); err != nil && !slackSays(err, "message_not_found") {
		return err
	}
	return a.threads.LinkSlackStatus(ctx, t.ID, "")
}

// HandleReaction ends a thread when a person crosses out its first message
// or one a person wrote in it. A cross on what an agent said is only an
// opinion.
func (a *Adapter) HandleReaction(ctx context.Context, channel, ts, name, user string) error {
	if !slices.Contains(endsThread, name) {
		return nil
	}
	t, err := a.threads.BySlack(ctx, channel, ts)
	if errors.Is(err, core.ErrNotFound) {
		var m threads.Message
		if m, err = a.threads.MessageBySlack(ctx, channel, ts); err == nil {
			if m.Author.Kind != threads.AuthorHuman {
				return nil
			}
			t, err = a.threads.Get(ctx, m.ThreadID)
		}
	}
	if errors.Is(err, core.ErrNotFound) {
		return nil // not a thread's
	}
	if err != nil || t.State == threads.StateDone {
		return err
	}
	a.mu.Lock()
	a.crossed[t.ID] = true
	a.mu.Unlock()
	return a.threads.Close(ctx, t.ID, a.name(ctx, user))
}

// slackSays reports whether an error is one of Slack's by these names.
func slackSays(err error, names ...string) bool {
	var e slack.SlackErrorResponse
	return errors.As(err, &e) && slices.Contains(names, e.Err)
}
