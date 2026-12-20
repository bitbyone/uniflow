package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/bitbyone/uniflow/internal/server/store/files"
	"github.com/bitbyone/uniflow/internal/server/store/localdb"
	"github.com/bitbyone/uniflow/internal/server/store/memstore"
	"github.com/bitbyone/uniflow/internal/server/store/postgres"
)

// Bootstrap is what the control plane needs before it can read anything
// else: ~/.config/uniflow/uniflow.yaml. All other configuration is set in
// the web UI.
type Bootstrap struct {
	Listen   string `yaml:"listen"`
	Database struct {
		// URL of PostgreSQL; empty runs one in Docker (localdb).
		URL string `yaml:"url"`
		// LocalPassword is the password of that one, made up once.
		LocalPassword string `yaml:"local_password,omitempty"`
	} `yaml:"database"`
}

type StartOptions struct {
	ConfigDir string
	Listen    string // overrides the bootstrap's
	Memory    bool   // keep state in memory, lost on restart
	SPA       fs.FS
	Log       *slog.Logger
}

// DefaultConfigDir is ~/.config/uniflow, or under $XDG_CONFIG_HOME.
func DefaultConfigDir() string {
	if x := os.Getenv("XDG_CONFIG_HOME"); x != "" {
		return filepath.Join(x, "uniflow")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "uniflow")
}

// Start runs the control plane until ctx ends.
func Start(ctx context.Context, o StartOptions) error {
	cfg, err := files.Open(o.ConfigDir)
	if err != nil {
		return err
	}
	boot, err := loadBootstrap(o.ConfigDir)
	if err != nil {
		return err
	}
	if o.Listen != "" {
		boot.Listen = o.Listen
	}
	var state StateStore
	if o.Memory {
		o.Log.Warn("state is kept in memory and lost on restart (--memory)")
		state = memstore.New()
	} else {
		pg, err := openState(ctx, o.ConfigDir, &boot, o.Log)
		if err != nil {
			return err
		}
		defer pg.Close()
		state = pg
	}
	s, err := New(ctx, state, cfg, o.SPA, o.Log)
	if err != nil {
		return err
	}
	o.Log.Info("configuration", "dir", o.ConfigDir)
	return s.Run(ctx, boot.Listen)
}

func openState(ctx context.Context, dir string, boot *Bootstrap, log *slog.Logger) (*postgres.Store, error) {
	url := boot.Database.URL
	if url == "" {
		if boot.Database.LocalPassword == "" {
			boot.Database.LocalPassword = randomHex(16)
			if err := saveBootstrap(dir, *boot); err != nil {
				return nil, err
			}
		}
		o := localdb.Defaults(boot.Database.LocalPassword)
		if err := localdb.Ensure(ctx, o, log); err != nil {
			return nil, err
		}
		url = o.URL()
	}
	// A database just started takes a moment to accept connections.
	deadline := time.Now().Add(60 * time.Second)
	for {
		pg, err := postgres.Open(ctx, url)
		if err == nil {
			return pg, nil
		}
		if time.Now().After(deadline) || ctx.Err() != nil {
			return nil, fmt.Errorf("database: %w", err)
		}
		time.Sleep(time.Second)
	}
}

func loadBootstrap(dir string) (Bootstrap, error) {
	b := Bootstrap{Listen: ":8080"}
	data, err := os.ReadFile(filepath.Join(dir, "uniflow.yaml"))
	if errors.Is(err, fs.ErrNotExist) {
		return b, saveBootstrap(dir, b)
	}
	if err != nil {
		return b, err
	}
	if err := yaml.Unmarshal(data, &b); err != nil {
		return b, fmt.Errorf("uniflow.yaml: %w", err)
	}
	return b, nil
}

// ServerURL is where the control plane of a configuration directory
// serves, for a command at the same machine: its listen address, its host
// the loopback where it listens on every address.
func ServerURL(dir string) string {
	b := Bootstrap{Listen: ":8080"}
	if data, err := os.ReadFile(filepath.Join(dir, "uniflow.yaml")); err == nil {
		_ = yaml.Unmarshal(data, &b)
	}
	host, port, err := net.SplitHostPort(b.Listen)
	if err != nil {
		return "http://127.0.0.1:8080"
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, port)
}

func saveBootstrap(dir string, b Bootstrap) error {
	data, err := yaml.Marshal(b)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "uniflow.yaml"), data, 0o600)
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
