// Command uniflow is the control plane: threads, Slack, the web UI and the
// workers' connections.
//
//	uniflow start [--config DIR] [--listen ADDR] [--memory]
//	uniflow state | validate --spec FILE | apply --spec FILE [--yes]
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/bitbyone/uniflow/internal/server/app"
	"github.com/bitbyone/uniflow/web"
)

var version = "dev"

const usage = `uniflow - the uniflow control plane

  uniflow start [--config DIR] [--listen ADDR] [--memory]
  uniflow state                       uniflow's configuration, as a plan
  uniflow validate --spec FILE|-      what a uniflow.plan/v1 would change
  uniflow apply --spec FILE|- [--yes] apply it, once you say so
  uniflow version

Configuration is in ~/.config/uniflow; everything but the address and the
database is set in the web UI.
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	switch os.Args[1] {
	case "start":
		start(os.Args[2:])
	case "state":
		state(os.Args[2:])
	case "validate":
		validate(os.Args[2:])
	case "apply":
		apply(os.Args[2:])
	case "version":
		fmt.Println(version)
	default:
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
}

func start(args []string) {
	fs := flag.NewFlagSet("start", flag.ExitOnError)
	dir := fs.String("config", app.DefaultConfigDir(), "configuration directory")
	listen := fs.String("listen", "", "address to serve on, rather than uniflow.yaml's")
	memory := fs.Bool("memory", false, "keep state in memory instead of PostgreSQL (lost on restart)")
	_ = fs.Parse(args)

	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	err := app.Start(ctx, app.StartOptions{ConfigDir: *dir, Listen: *listen, Memory: *memory, SPA: web.Dist(), Log: log})
	if err != nil {
		log.Error("uniflow", "err", err)
		os.Exit(1)
	}
}
