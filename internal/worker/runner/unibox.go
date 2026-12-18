package runner

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/bitbyone/uniflow/internal/protocol"
)

// Unibox runs an agent as `unibox run --spec` in a detached tmux session,
// so a person can attach to it (see ADR 0004).
type Unibox struct {
	Bin     string // unibox binary
	Tmux    string // tmux binary
	Git     string // git binary, for env repositories
	Dir     string // where specs and session logs go
	SSHHost string // how a person reaches this machine
}

func (u *Unibox) Name() string { return "unibox" }

// UniboxSpec is the unibox.run/v1 spec of a run.
func UniboxSpec(spec protocol.RunSpec) map[string]any {
	nullable := func(s string) any {
		if s == "" {
			return nil
		}
		return s
	}
	repos := []map[string]any{}
	for _, r := range spec.Repos {
		repos = append(repos, map[string]any{
			"repo": r.URL, "source": "clone",
			"branch": map[string]any{"name": r.Branch.Name, "create": r.Branch.Create, "from": nullable(r.Branch.From)},
		})
	}
	return map[string]any{
		"kind": "unibox.run/v1", "name": TaskName(spec), "env": spec.Env, "sandbox": nil,
		"agent": nullable(spec.Agent), "model": nullable(spec.Model), "effort": nullable(spec.Effort),
		// Removed by uniflow when the task ends, not when a session does,
		// so that an interrupted one can be resumed.
		"resume": false, "rm": false,
		"prompt": spec.Prompt, "repos": repos,
	}
}

// TaskName is the unibox task of a run.
func TaskName(spec protocol.RunSpec) string { return fmt.Sprintf("uf-%d-%d", spec.TaskID, spec.RunID) }

func sessionName(runID int64) string { return fmt.Sprintf("uniflow-%d", runID) }

func (u *Unibox) Start(ctx context.Context, spec protocol.RunSpec) (Session, error) {
	if err := os.MkdirAll(u.Dir, 0o700); err != nil {
		return nil, err
	}
	if err := u.ensureEnv(ctx, spec); err != nil {
		return nil, err
	}
	b, err := json.MarshalIndent(UniboxSpec(spec), "", "  ")
	if err != nil {
		return nil, err
	}
	specFile := filepath.Join(u.Dir, fmt.Sprintf("run-%d.json", spec.RunID))
	logFile := filepath.Join(u.Dir, fmt.Sprintf("run-%d.log", spec.RunID))
	if err := os.WriteFile(specFile, b, 0o600); err != nil {
		return nil, err
	}
	s := &tmuxSession{u: u, name: sessionName(spec.RunID), task: TaskName(spec),
		done: make(chan struct{}), logs: make(chan string, 256), stopped: make(chan struct{})}
	cmd := fmt.Sprintf("%s run --spec %s", shellQuote(u.Bin), shellQuote(specFile))
	if err := s.tmux(ctx, "new-session", "-d", "-s", s.name, "-x", "200", "-y", "50", cmd); err != nil {
		return nil, err
	}
	if err := s.tmux(ctx, "pipe-pane", "-t", s.name, "-o", "cat >> "+shellQuote(logFile)); err != nil {
		_ = s.tmux(ctx, "kill-session", "-t", s.name)
		return nil, err
	}
	go s.tail(logFile)
	go s.watch()
	return s, nil
}

// ensureEnv adds the run's env to unibox when unibox does not know it,
// from a clone of its repository under Dir/envs. Its args and secrets are
// still the person's to give, as `unibox run` asks for them.
func (u *Unibox) ensureEnv(ctx context.Context, spec protocol.RunSpec) error {
	src := spec.EnvSource
	if src == nil || run(ctx, u.Bin, "env", "show", spec.Env) == nil {
		return nil
	}
	dir := filepath.Join(u.Dir, "envs", spec.Env)
	if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
		if err := run(ctx, u.Git, "clone", "--depth", "1", "--quiet", "--", src.Repo, dir); err != nil {
			return err
		}
	}
	return run(ctx, u.Bin, "--yes", "env", "add", spec.Env, filepath.Join(dir, filepath.FromSlash(src.File)))
}

func run(ctx context.Context, bin string, args ...string) error {
	out, err := exec.CommandContext(ctx, bin, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %s: %w: %s", filepath.Base(bin), strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return nil
}

type tmuxSession struct {
	u          *Unibox
	name, task string
	done       chan struct{}
	err        error
	logs       chan string
	stopped    chan struct{}
	stopOnce   sync.Once
}

func (s *tmuxSession) AttachCommand() string {
	attach := s.u.Tmux + " attach -t " + s.name
	if s.u.SSHHost == "" {
		return attach
	}
	return fmt.Sprintf("ssh %s -t %s", s.u.SSHHost, attach)
}

func (s *tmuxSession) Done() <-chan struct{} { return s.done }
func (s *tmuxSession) Err() error            { return s.err }
func (s *tmuxSession) Logs() <-chan string   { return s.logs }

// Notify types one line into the agent's session, as a person would.
func (s *tmuxSession) Notify(ctx context.Context, text string) error {
	if err := s.tmux(ctx, "send-keys", "-t", s.name, "-l", text); err != nil {
		return err
	}
	return s.tmux(ctx, "send-keys", "-t", s.name, "Enter")
}

func (s *tmuxSession) Stop(ctx context.Context) error {
	var err error
	s.stopOnce.Do(func() {
		close(s.stopped)
		_ = s.tmux(ctx, "kill-session", "-t", s.name)
		// Refused while the task holds work the forge lacks; it stays then.
		out, rmErr := exec.CommandContext(ctx, s.u.Bin, "--yes", "task", "rm", s.task).CombinedOutput()
		if rmErr != nil {
			err = fmt.Errorf("unibox task rm %s: %w: %s", s.task, rmErr, strings.TrimSpace(string(out)))
		}
	})
	return err
}

func (s *tmuxSession) watch() {
	t := time.NewTicker(2 * time.Second)
	defer t.Stop()
	defer close(s.done)
	for {
		select {
		case <-s.stopped:
			return
		case <-t.C:
			if err := s.tmux(context.Background(), "has-session", "-t", s.name); err != nil {
				select {
				case <-s.stopped:
				default:
					s.err = errors.New("the session ended")
				}
				return
			}
		}
	}
}

func (s *tmuxSession) tail(path string) {
	var f *os.File
	for f == nil {
		var err error
		if f, err = os.Open(path); err != nil {
			select {
			case <-s.stopped:
				return
			case <-s.done:
				return
			case <-time.After(500 * time.Millisecond):
			}
		}
	}
	defer f.Close()
	r := bufio.NewReader(f)
	for {
		line, err := r.ReadString('\n')
		if line != "" && err == nil {
			select {
			case s.logs <- strings.TrimRight(line, "\r\n"):
			default:
			}
			continue
		}
		if err != nil && !errors.Is(err, io.EOF) {
			return
		}
		select {
		case <-s.stopped:
			return
		case <-s.done:
			return
		case <-time.After(300 * time.Millisecond):
		}
	}
}

func (s *tmuxSession) tmux(ctx context.Context, args ...string) error {
	out, err := exec.CommandContext(ctx, s.u.Tmux, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("tmux %s: %w: %s", args[0], err, strings.TrimSpace(string(out)))
	}
	return nil
}

func shellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
