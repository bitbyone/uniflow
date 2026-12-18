// Command uniflow-server is the control plane: tasks, Slack, the web UI
// and the workers' connections.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/bitbyone/uniflow/internal/server/app"
	"github.com/bitbyone/uniflow/web"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, log); err != nil {
		log.Error("uniflow-server", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, log *slog.Logger) error {
	cfg := app.ConfigFromEnv()
	st, closeStore, err := app.OpenStore(ctx, cfg, log)
	if err != nil {
		return err
	}
	defer closeStore()
	srv, err := app.New(ctx, cfg, st, web.Dist(), log)
	if err != nil {
		return err
	}
	return srv.Run(ctx)
}
