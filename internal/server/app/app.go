package app

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/api"
	"github.com/bitbyone/uniflow/internal/server/bus"
	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/gitrepo"
	"github.com/bitbyone/uniflow/internal/server/hub"
	"github.com/bitbyone/uniflow/internal/server/mcpclient"
	"github.com/bitbyone/uniflow/internal/server/render"
	"github.com/bitbyone/uniflow/internal/server/slack"
)

// Server is the control plane, wired.
type Server struct {
	Domain  *Domain
	Handler http.Handler
	log     *slog.Logger
	events  *bus.Bus

	settings atomic.Pointer[config.Settings]
	slackMu  sync.Mutex
	slack    *slackConn
}

// New wires the control plane on its store.
func New(ctx context.Context, st Store, spa fs.FS, log *slog.Logger) (*Server, error) {
	s := &Server{log: log, events: bus.New()}
	h := hub.New(log)
	kroki := render.NewKroki(func() string { return s.current().KrokiURL })
	s.Domain = NewDomain(st, s.events, h, kroki, gitrepo.Git{}, mcpclient.Client{}, log)
	h.SetHandler(s.Domain.Runs, s.Domain.Fleet)
	if err := s.Domain.EnsureDefaults(ctx); err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.Handle("GET "+protocol.ConnectPath, h)
	api.Routes(mux, api.Deps{
		Config: s.Domain.Config, Projects: s.Domain.Projects, Fleet: s.Domain.Fleet,
		Threads: s.Domain.Threads, Plans: s.Domain.Plans, Runs: s.Domain.Runs, Knowledge: s.Domain.Knowledge, MCPs: s.Domain.MCPs, Blocks: s.Domain.Blocks, Events: s.events, SPA: spa, Log: log,
		SlackManifest: slack.Manifest,
	})
	s.Handler = mux
	return s, nil
}

func (s *Server) current() config.Settings {
	if p := s.settings.Load(); p != nil {
		return *p
	}
	return config.Settings{}
}

// Run serves on listen until ctx ends, applying settings as they change.
func (s *Server) Run(ctx context.Context, listen string) error {
	if err := s.applySettings(ctx); err != nil {
		return err
	}
	go s.watchSettings(ctx)
	go s.Domain.Runs.Run(ctx)
	go s.Domain.Knowledge.Run(ctx)
	go s.Domain.MCPs.Run(ctx)
	defer s.stopSlack()
	srv := &http.Server{Addr: listen, Handler: s.Handler, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()
	s.log.Info("uniflow control plane listening", "addr", listen)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func (s *Server) watchSettings(ctx context.Context) {
	ch, done := s.events.Subscribe()
	defer done()
	for {
		select {
		case <-ctx.Done():
			return
		case e, ok := <-ch:
			if !ok {
				return
			}
			if e.Kind != core.LiveConfigUpdated {
				continue
			}
			if err := s.applySettings(ctx); err != nil {
				s.log.Error("apply settings", "err", err)
			}
		}
	}
}

// applySettings takes the settings as they are now: Kroki reads them on
// each use, Slack reconnects when its tokens change.
func (s *Server) applySettings(ctx context.Context) error {
	cur, err := s.Domain.Config.Settings(ctx)
	if err != nil {
		return err
	}
	s.settings.Store(&cur)
	s.syncSlack(ctx, cur.Slack)
	return nil
}
