// Package localdb runs PostgreSQL in a Docker container for a control
// plane that has no database configured: `uniflow start` just works.
package localdb

import (
	"context"
	"fmt"
	"log/slog"
	"os/exec"
	"strings"
)

type Options struct {
	Container string // container name
	Volume    string // data volume name
	Port      int    // on 127.0.0.1
	Password  string
	Image     string
}

func Defaults(password string) Options {
	return Options{Container: "uniflow-postgres", Volume: "uniflow-pgdata", Port: 55432, Password: password, Image: "postgres:17-alpine"}
}

// URL is how to reach the database the container serves.
func (o Options) URL() string {
	return fmt.Sprintf("postgres://uniflow:%s@127.0.0.1:%d/uniflow?sslmode=disable", o.Password, o.Port)
}

// Ensure starts the container, creating it the first time. It does not
// wait for PostgreSQL to accept connections.
func Ensure(ctx context.Context, o Options, log *slog.Logger) error {
	if _, err := exec.LookPath("docker"); err != nil {
		return fmt.Errorf("no database configured and no docker to run one: set database.url in uniflow.yaml")
	}
	state, err := docker(ctx, "inspect", "-f", "{{.State.Running}}", o.Container)
	switch {
	case err == nil && state == "true":
		return nil
	case err == nil:
		log.Info("starting the database container", "container", o.Container)
		_, err = docker(ctx, "start", o.Container)
		return err
	}
	log.Info("creating the database container", "container", o.Container, "image", o.Image, "port", o.Port)
	_, err = docker(ctx, "run", "-d", "--name", o.Container, "--restart", "unless-stopped",
		"-e", "POSTGRES_DB=uniflow", "-e", "POSTGRES_USER=uniflow", "-e", "POSTGRES_PASSWORD="+o.Password,
		"-v", o.Volume+":/var/lib/postgresql/data",
		"-p", fmt.Sprintf("127.0.0.1:%d:5432", o.Port), o.Image)
	return err
}

func docker(ctx context.Context, args ...string) (string, error) {
	out, err := exec.CommandContext(ctx, "docker", args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("docker %s: %w: %s", args[0], err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}
