package slack

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/slack-go/slack"

	"github.com/bitbyone/uniflow/internal/server/core/plans"
)

// The channels a plan finds, makes and invites people to (plans.Channels).

// FindChannel is a channel by its name, public or private, archived ones
// aside. A public one the app is not in yet, it joins: it hears and says
// nothing in a channel from outside.
func (a *Adapter) FindChannel(ctx context.Context, name string) (string, bool, error) {
	p := &slack.GetConversationsParameters{ExcludeArchived: true, Limit: 1000, Types: []string{"public_channel", "private_channel"}}
	for {
		chs, next, err := a.api.GetConversationsContext(ctx, p)
		if err != nil {
			return "", false, fmt.Errorf("list Slack's channels: %w", err)
		}
		for _, c := range chs {
			if c.Name != name {
				continue
			}
			if !c.IsMember {
				if _, _, _, err := a.api.JoinConversationContext(ctx, c.ID); err != nil {
					return "", false, fmt.Errorf("the app is not in #%s and cannot join it (%w): write /invite @uniflow there", name, err)
				}
				a.mu.Lock()
				delete(a.seen, c.ID)
				a.mu.Unlock()
			}
			return c.ID, true, nil
		}
		if next == "" {
			return "", false, nil
		}
		p.Cursor = next
	}
}

// seenChannel is a channel as Slack last told of it, and when.
type seenChannel struct {
	plans.Channel
	at time.Time
}

// channelFresh is how long what Slack said of a channel is taken for true:
// every open page asks.
const channelFresh = time.Minute

// Channel is a channel as Slack knows it.
func (a *Adapter) Channel(ctx context.Context, id string) (plans.Channel, error) {
	a.mu.Lock()
	was, ok := a.seen[id]
	a.mu.Unlock()
	if ok && time.Since(was.at) < channelFresh {
		return was.Channel, nil
	}
	out := plans.Channel{ID: id}
	c, err := a.api.GetConversationInfoContext(ctx, &slack.GetConversationInfoInput{ChannelID: id, IncludeNumMembers: true})
	switch {
	case err != nil && strings.Contains(err.Error(), "channel_not_found"):
	case err != nil:
		return out, fmt.Errorf("ask Slack about channel %s: %w", id, err)
	default:
		out = plans.Channel{ID: id, Name: c.Name, About: cmpOr(c.Purpose.Value, c.Topic.Value), Private: c.IsPrivate, People: c.NumMembers, Member: c.IsMember}
	}
	me, err := a.whoami(ctx)
	if err != nil {
		return out, fmt.Errorf("ask Slack which workspace this is: %w", err)
	}
	out.Team = me.TeamID
	out.URL = strings.TrimSuffix(me.URL, "/") + "/archives/" + id
	a.mu.Lock()
	a.seen[id] = seenChannel{Channel: out, at: time.Now()}
	a.mu.Unlock()
	return out, nil
}

// CreateChannel makes a channel, which the app is in, having made it.
func (a *Adapter) CreateChannel(ctx context.Context, name string, private bool) (string, error) {
	c, err := a.api.CreateConversationContext(ctx, slack.CreateConversationParams{ChannelName: name, IsPrivate: private})
	if err != nil {
		return "", fmt.Errorf("make channel #%s: %w", name, err)
	}
	return c.ID, nil
}

// Invite asks people into a channel by the names Slack shows them by.
func (a *Adapter) Invite(ctx context.Context, channelID string, people []string) error {
	users, err := a.api.GetUsersContext(ctx)
	if err != nil {
		return fmt.Errorf("list Slack's people: %w", err)
	}
	var ids, unknown []string
	for _, name := range people {
		id := ""
		for _, u := range users {
			if !u.Deleted && !u.IsBot && goesBy(u, name) {
				id = u.ID
				break
			}
		}
		if id == "" {
			unknown = append(unknown, name)
			continue
		}
		ids = append(ids, id)
	}
	if len(ids) > 0 {
		if _, err := a.api.InviteUsersToConversationContext(ctx, channelID, ids...); err != nil && !strings.Contains(err.Error(), "already_in_channel") {
			return fmt.Errorf("invite %s: %w", strings.Join(people, ", "), err)
		}
	}
	if len(unknown) > 0 {
		return fmt.Errorf("no one in Slack is named %s", strings.Join(unknown, ", "))
	}
	return nil
}

// goesBy reports whether a person goes by a name: shown, real or their
// handle, in any case.
func goesBy(u slack.User, name string) bool {
	for _, n := range []string{u.Profile.DisplayName, u.RealName, u.Name} {
		if n != "" && strings.EqualFold(n, name) {
			return true
		}
	}
	return false
}

// People are those of the workspace, bots and those who left aside.
func (a *Adapter) People(ctx context.Context) ([]plans.Someone, error) {
	users, err := a.api.GetUsersContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("list Slack's people: %w", err)
	}
	out := []plans.Someone{}
	for _, u := range users {
		if !u.Deleted && !u.IsBot && u.ID != "USLACKBOT" {
			out = append(out, plans.Someone{SlackUser: u.ID, Name: cmpOr(u.Profile.DisplayName, u.RealName, u.Name, u.ID)})
		}
	}
	return out, nil
}
