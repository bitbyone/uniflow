package app

import (
	"context"

	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/slack"
)

type slackConn struct {
	settings config.Slack
	stop     context.CancelFunc
}

// syncSlack connects, reconnects or disconnects Slack to match settings.
func (s *Server) syncSlack(ctx context.Context, want config.Slack) {
	s.slackMu.Lock()
	defer s.slackMu.Unlock()
	if s.slack != nil && s.slack.settings == want {
		return
	}
	if s.slack != nil {
		s.slack.stop()
		s.slack = nil
		s.log.Info("Slack disconnected")
	}
	if !want.Ready() {
		return
	}
	api, sm := slack.Connect(want.AppToken, want.BotToken)
	a := slack.New(slack.Deps{
		API: api, Threads: s.Domain.Threads, Projects: s.Domain.Projects, Personas: s.Domain.Config, Guard: s.Domain.Runs,
		Manager: slack.Manage(want.UserToken), Dial: slack.Connect,
		Public: func() string { return s.current().PublicURL }, Log: s.log,
	})
	s.Domain.Config.SetSlackApps(a)
	s.Domain.Plans.SetChannels(a)
	ctx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	s.slack = &slackConn{settings: want, stop: func() { s.Domain.Plans.SetChannels(nil); s.Domain.Config.SetSlackApps(nil); cancel() }}
	go a.Run(ctx, sm, s.events)
	s.log.Info("Slack connecting (Socket Mode)")
}

func (s *Server) stopSlack() {
	s.slackMu.Lock()
	defer s.slackMu.Unlock()
	if s.slack != nil {
		s.slack.stop()
		s.slack = nil
	}
}
