// Command uniworker runs on each machine that runs agents. It registers
// with the control plane once, then connects and runs what it is given,
// with the settings the person gives it in the web UI.
//
//	uniworker register <control plane URL> [--name NAME]
//	uniworker check
//	uniworker start
package main

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"

	"go.yaml.in/yaml/v3"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/worker/bridge"
	"github.com/bitbyone/uniflow/internal/worker/machine"
)

var version = "dev"

const usage = `uniworker - a uniflow worker

  uniworker register <control plane URL> [--name NAME] [--config DIR]
      announce this machine; approve it in the web UI (Workers)
  uniworker check
      what this machine has for runs: unibox, Rex, envs with uniflow's kit
  uniworker start [--config DIR]
      connect and run agents, as the web UI sets this worker up
  uniworker version
`

// identity is ~/.config/uniflow/worker.yaml.
type identity struct {
	Server string `yaml:"server"`
	ID     string `yaml:"id"`
	Secret string `yaml:"secret"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "register":
		err = register(os.Args[2:])
	case "check":
		check(context.Background())
	case "start":
		err = start(os.Args[2:])
	case "version":
		fmt.Println(version)
	default:
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "uniworker:", err)
		os.Exit(1)
	}
}

func register(args []string) error {
	host, _ := os.Hostname()
	fs := flag.NewFlagSet("register", flag.ExitOnError)
	dir := fs.String("config", defaultConfigDir(), "configuration directory")
	name := fs.String("name", slug(host), "this worker's name in uniflow")
	_ = fs.Parse(reorder(args))
	if fs.NArg() != 1 {
		return errors.New("usage: uniworker register <control plane URL> [--name NAME]")
	}
	server := strings.TrimRight(fs.Arg(0), "/")
	if !strings.HasPrefix(server, "http://") && !strings.HasPrefix(server, "https://") {
		server = "http://" + server
	}
	id := identity{Server: server, ID: *name, Secret: randomHex(32)}
	if old, err := load(*dir); err == nil && old.Server == server && old.ID == id.ID {
		id.Secret = old.Secret // registering again keeps the credential
	}
	ctx := context.Background()
	if err := bridge.Register(ctx, server, protocol.Register{WorkerID: id.ID, Hostname: host, Secret: id.Secret}); err != nil {
		return err
	}
	if err := save(*dir, id); err != nil {
		return err
	}
	fmt.Printf("Registered %q with %s.\n\n", id.ID, server)
	check(ctx)
	fmt.Printf("\nApprove it in the web UI: %s/workers\nThen run: uniworker start\n", server)
	return nil
}

// check prints what the machine has for runs, as the worker reports it.
func check(ctx context.Context) {
	m := machine.Finder{Unibox: "unibox", Rex: "rex"}.Find(ctx)
	fmt.Printf("unibox  %s\nRex     %s\n", cmp.Or(m.Unibox, "missing"), cmp.Or(m.Rex, "missing"))
	for _, e := range m.Envs {
		kit := "without uniflow's kit"
		if e.Kit != "" {
			kit = "kit " + e.Kit
		}
		fmt.Printf("env     %s: %s\n", e.Name, kit)
	}
	for _, p := range m.Problems {
		fmt.Printf("problem %s\n", p)
	}
}

func start(args []string) error {
	fs := flag.NewFlagSet("start", flag.ExitOnError)
	dir := fs.String("config", defaultConfigDir(), "configuration directory")
	_ = fs.Parse(args)
	id, err := load(*dir)
	if err != nil {
		return err
	}
	host, _ := os.Hostname()
	home, _ := os.UserHomeDir()
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	b := bridge.New(bridge.Identity{ServerURL: id.Server, WorkerID: id.ID, Secret: id.Secret, Hostname: host, Version: version},
		filepath.Join(home, ".local", "state", "uniflow"), log)
	defer b.Close()
	log.Info("uniworker starting", "worker", id.ID, "control_plane", id.Server)
	b.Run(ctx)
	return nil
}

func defaultConfigDir() string {
	if x := os.Getenv("XDG_CONFIG_HOME"); x != "" {
		return filepath.Join(x, "uniflow")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "uniflow")
}

func load(dir string) (identity, error) {
	var id identity
	data, err := os.ReadFile(filepath.Join(dir, "worker.yaml"))
	if errors.Is(err, fs.ErrNotExist) {
		return id, errors.New("not registered yet: run uniworker register <control plane URL>")
	}
	if err != nil {
		return id, err
	}
	return id, yaml.Unmarshal(data, &id)
}

func save(dir string, id identity) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	data, err := yaml.Marshal(id)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "worker.yaml"), data, 0o600)
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

var notSlug = regexp.MustCompile(`[^a-z0-9-]+`)

func slug(s string) string {
	s = strings.Trim(notSlug.ReplaceAllString(strings.ToLower(s), "-"), "-")
	if s == "" {
		return "worker"
	}
	return s
}

// reorder puts flags before arguments, so that both orders work.
func reorder(args []string) []string {
	var flags, rest []string
	for i := 0; i < len(args); i++ {
		if strings.HasPrefix(args[i], "-") {
			flags = append(flags, args[i])
			if !strings.Contains(args[i], "=") && i+1 < len(args) {
				flags = append(flags, args[i+1])
				i++
			}
			continue
		}
		rest = append(rest, args[i])
	}
	return append(flags, rest...)
}
