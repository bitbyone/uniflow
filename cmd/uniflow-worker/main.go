// Command uniflow-worker runs on each machine that runs agents: it
// connects to uniflow-server, runs agents in unibox and serves their tools.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/worker/bridge"
	"github.com/bitbyone/uniflow/internal/worker/runner"
)

var version = "dev"

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, log); err != nil {
		log.Error("uniflow-worker", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, log *slog.Logger) error {
	host, _ := os.Hostname()
	token := os.Getenv("UNIFLOW_WORKER_TOKEN")
	if token == "" {
		return errors.New("UNIFLOW_WORKER_TOKEN is required")
	}
	slots, err := strconv.Atoi(env("UNIFLOW_SLOTS", "2"))
	if err != nil {
		return fmt.Errorf("UNIFLOW_SLOTS: %w", err)
	}
	mcpListen := env("UNIFLOW_MCP_LISTEN", "127.0.0.1:7071")

	var r runner.Runner
	switch kind := env("UNIFLOW_RUNNER", "demo"); kind {
	case "demo":
		step, err := time.ParseDuration(env("UNIFLOW_DEMO_STEP", "2s"))
		if err != nil {
			return fmt.Errorf("UNIFLOW_DEMO_STEP: %w", err)
		}
		r = &runner.Demo{MCPURL: "http://" + mcpListen + "/mcp", Step: step}
		log.Warn("demo runner: a scripted agent stands in for real ones (UNIFLOW_RUNNER=unibox runs them)")
	case "unibox":
		home, _ := os.UserHomeDir()
		r = &runner.Unibox{
			Bin: env("UNIFLOW_UNIBOX", "unibox"), Tmux: env("UNIFLOW_TMUX", "tmux"),
			Dir:     env("UNIFLOW_WORK_DIR", filepath.Join(home, ".local", "state", "uniflow")),
			SSHHost: os.Getenv("UNIFLOW_SSH_HOST"),
		}
	default:
		return fmt.Errorf("UNIFLOW_RUNNER %q: demo or unibox", kind)
	}

	b := bridge.New(bridge.Config{
		ServerURL: env("UNIFLOW_SERVER_URL", "ws://127.0.0.1:8080/api/workers/connect"),
		Token:     token,
		Hello: protocol.Hello{
			WorkerID: env("UNIFLOW_WORKER_ID", host), Hostname: host, Version: version,
			Envs: list(os.Getenv("UNIFLOW_ENVS")), Agents: list(os.Getenv("UNIFLOW_AGENTS")),
			Slots: slots, SSHHost: os.Getenv("UNIFLOW_SSH_HOST"),
		},
	}, r, log)

	mux := http.NewServeMux()
	mux.Handle("/mcp", b.Tools())
	srv := &http.Server{Addr: mcpListen, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		_ = srv.Close()
	}()
	go func() {
		log.Info("agent tools (MCP) listening", "addr", mcpListen)
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			log.Error("MCP endpoint", "err", err)
		}
	}()
	b.Run(ctx)
	return nil
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func list(s string) []string {
	var out []string
	for _, v := range strings.Split(s, ",") {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}
