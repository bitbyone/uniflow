package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/bitbyone/uniflow/internal/server/api"
	"github.com/bitbyone/uniflow/internal/server/bus"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/hub"
	"github.com/bitbyone/uniflow/internal/server/render"
	"github.com/bitbyone/uniflow/internal/server/store/memstore"
	"github.com/bitbyone/uniflow/internal/server/store/postgres"
)

// Config is uniflow-server's deployment configuration, from the
// environment. What a person tunes at run time is in the database.
type Config struct {
	Listen        string // UNIFLOW_LISTEN
	DatabaseURL   string // UNIFLOW_DATABASE_URL; empty keeps everything in memory
	WorkerToken   string // UNIFLOW_WORKER_TOKEN
	KrokiURL      string // UNIFLOW_KROKI_URL
	SlackAppToken string // UNIFLOW_SLACK_APP_TOKEN
	SlackBotToken string // UNIFLOW_SLACK_BOT_TOKEN
	// SeedDemo creates a demo project when there is none
	// (UNIFLOW_SEED_DEMO=true), for local runs.
	SeedDemo bool
}

func ConfigFromEnv() Config {
	return Config{
		Listen:        envOr("UNIFLOW_LISTEN", ":8080"),
		DatabaseURL:   os.Getenv("UNIFLOW_DATABASE_URL"),
		WorkerToken:   os.Getenv("UNIFLOW_WORKER_TOKEN"),
		KrokiURL:      os.Getenv("UNIFLOW_KROKI_URL"),
		SlackAppToken: os.Getenv("UNIFLOW_SLACK_APP_TOKEN"),
		SlackBotToken: os.Getenv("UNIFLOW_SLACK_BOT_TOKEN"),
		SeedDemo:      os.Getenv("UNIFLOW_SEED_DEMO") == "true",
	}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// Server is uniflow-server, wired.
type Server struct {
	Domain  *Domain
	Handler http.Handler
	cfg     Config
	log     *slog.Logger
	closers []func()
}

// OpenStore opens PostgreSQL, or memory when no database is configured.
func OpenStore(ctx context.Context, cfg Config, log *slog.Logger) (Store, func(), error) {
	if cfg.DatabaseURL == "" {
		log.Warn("no UNIFLOW_DATABASE_URL: keeping everything in memory, lost on restart")
		return memstore.New(), func() {}, nil
	}
	pg, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, nil, err
	}
	return pg, pg.Close, nil
}

// New wires the server on a store.
func New(ctx context.Context, cfg Config, st Store, spa fs.FS, log *slog.Logger) (*Server, error) {
	if cfg.WorkerToken == "" {
		return nil, errors.New("UNIFLOW_WORKER_TOKEN is required: workers authenticate with it")
	}
	events := bus.New()
	h := hub.New(cfg.WorkerToken, log)
	d := NewDomain(st, events, h, render.NewKroki(cfg.KrokiURL), log)
	h.SetHandler(d.Runs)
	if err := d.Config.EnsureDefaults(ctx); err != nil {
		return nil, fmt.Errorf("seed configuration: %w", err)
	}
	if cfg.SeedDemo {
		if err := seedDemo(ctx, d); err != nil {
			return nil, fmt.Errorf("seed demo project: %w", err)
		}
	}
	mux := http.NewServeMux()
	mux.Handle("GET /api/workers/connect", h)
	api.Routes(mux, api.Deps{
		Config: d.Config, Projects: d.Projects, Fleet: d.Fleet, Tasks: d.Tasks, Runs: d.Runs,
		Events: events, SPA: spa, Log: log,
	})
	s := &Server{Domain: d, Handler: mux, cfg: cfg, log: log}
	if cfg.SlackAppToken != "" && cfg.SlackBotToken != "" {
		if err := s.startSlack(ctx, events); err != nil {
			return nil, err
		}
	} else {
		log.Info("Slack is off: set UNIFLOW_SLACK_APP_TOKEN and UNIFLOW_SLACK_BOT_TOKEN to turn it on")
	}
	return s, nil
}

func seedDemo(ctx context.Context, d *Domain) error {
	ps, err := d.Projects.List(ctx)
	if err != nil || len(ps) > 0 {
		return err
	}
	_, err = d.Projects.Save(ctx, projects.Project{
		Name: "demo", Env: "uniflow", Persona: "engineer",
		Repos: []projects.Repo{{URL: "https://github.com/bitbyone/uniflow.git", BaseBranch: "main"}},
	})
	return err
}

// Run serves until ctx ends.
func (s *Server) Run(ctx context.Context) error {
	defer func() {
		for _, c := range s.closers {
			c()
		}
	}()
	go s.Domain.Runs.Run(ctx)
	srv := &http.Server{Addr: s.cfg.Listen, Handler: s.Handler, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()
	s.log.Info("uniflow-server listening", "addr", s.cfg.Listen)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
