package config

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/bitbyone/uniflow/internal/server/core"
)

// Approver is someone who may apply a plan from Slack: their Slack user
// ID, and the name to show them by. A name alone would not do, as people
// change their own.
type Approver struct {
	SlackUser string `json:"slack_user"`
	Name      string `json:"name"`
}

func (s *Service) Approvers(ctx context.Context) ([]Approver, error) {
	return s.store.ListApprovers(ctx)
}

// SetApprovers says who may apply plans from Slack; no one named leaves it
// to anyone in the channel.
func (s *Service) SetApprovers(ctx context.Context, as []Approver) error {
	for _, a := range as {
		if strings.TrimSpace(a.SlackUser) == "" {
			return fmt.Errorf("an approver needs a Slack user: %w", core.ErrInvalid)
		}
	}
	return core.Commit(ctx, s.tx, s.pub, func(ctx context.Context) error {
		core.OutboxFrom(ctx).Publish(core.LiveEvent{Kind: core.LiveConfigUpdated})
		return s.store.SetApprovers(ctx, as)
	})
}

// MayApprove reports whether a Slack user may apply plans, and if not, the
// names of those who may.
func (s *Service) MayApprove(ctx context.Context, slackUser string) (bool, []string, error) {
	as, err := s.store.ListApprovers(ctx)
	if err != nil || len(as) == 0 || slices.ContainsFunc(as, func(a Approver) bool { return a.SlackUser == slackUser }) {
		return err == nil, nil, err
	}
	var names []string
	for _, a := range as {
		names = append(names, a.Name)
	}
	return false, names, nil
}
