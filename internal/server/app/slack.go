package app

import (
	"context"

	"github.com/bitbyone/uniflow/internal/server/bus"
	"github.com/bitbyone/uniflow/internal/server/slack"
)

func (s *Server) startSlack(ctx context.Context, events *bus.Bus) error {
	api, sm := slack.Connect(s.cfg.SlackAppToken, s.cfg.SlackBotToken)
	a := slack.New(api, s.Domain.Tasks, s.Domain.Projects, s.log)
	ctx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	s.closers = append(s.closers, cancel)
	go a.Run(ctx, sm, events)
	s.log.Info("Slack is on (Socket Mode)")
	return nil
}
