package runner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/bitbyone/uniflow/internal/protocol"
)

// Unibox runs an agent as `unibox run --spec` in a session of Rex's
// server, which keeps it whether or not anyone looks, and in which a
// person can open it (see ADR 0009).
type Unibox struct {
	Bin string // unibox binary
	Rex string // rex binary
	Dir string // where specs go
	// Poll is how often the screen is read for the run's log.
	Poll time.Duration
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

// SessionName is the Rex session of a run.
func SessionName(runID int64) string { return fmt.Sprintf("uniflow-%d", runID) }

func (u *Unibox) Start(ctx context.Context, spec protocol.RunSpec) (Session, error) {
	if err := os.MkdirAll(u.Dir, 0o700); err != nil {
		return nil, err
	}
	b, err := json.MarshalIndent(UniboxSpec(spec), "", "  ")
	if err != nil {
		return nil, err
	}
	specFile := filepath.Join(u.Dir, fmt.Sprintf("run-%d.json", spec.RunID))
	if err := os.WriteFile(specFile, b, 0o600); err != nil {
		return nil, err
	}
	name := SessionName(spec.RunID)
	out, err := u.rex(ctx, "new", name, "--json", "--shell=none", "--", u.Bin, "run", "--spec", specFile)
	if err != nil {
		return nil, err
	}
	var made struct {
		Session string `json:"session_id"`
		Windows []struct {
			Blocks []string `json:"block_ids"`
		} `json:"initial_windows"`
	}
	if err := json.Unmarshal([]byte(out), &made); err != nil || made.Session == "" || len(made.Windows) == 0 || len(made.Windows[0].Blocks) == 0 {
		return nil, fmt.Errorf("rex said nothing of the session it made: %s", strings.TrimSpace(out))
	}
	s := &rexSession{u: u, name: name, id: made.Session, block: made.Windows[0].Blocks[0], task: TaskName(spec),
		done: make(chan struct{}), logs: make(chan string, 256), stopped: make(chan struct{})}
	go s.wait()
	go s.capture()
	return s, nil
}

type rexSession struct {
	u                     *Unibox
	name, id, block, task string
	done                  chan struct{}
	err                   error
	logs                  chan string
	stopped               chan struct{}
	stopOnce              sync.Once
}

// AttachCommand opens the session in Rex on the worker's machine; a Rex
// that reaches the machine as a remote host opens it with -S.
func (s *rexSession) AttachCommand() string { return s.u.Rex + " focus -s " + s.name }

func (s *rexSession) Done() <-chan struct{} { return s.done }
func (s *rexSession) Err() error            { return s.err }
func (s *rexSession) Logs() <-chan string   { return s.logs }

// Notify types one line into the agent's terminal, as a person would.
func (s *rexSession) Notify(ctx context.Context, text string) error {
	_, err := s.u.rex(ctx, "send", "--submit", "-s", s.id, "-b", s.block, "--", text)
	return err
}

func (s *rexSession) Stop(ctx context.Context) error {
	var err error
	s.stopOnce.Do(func() {
		close(s.stopped)
		_, _ = s.u.rex(ctx, "api", "call", "-s", s.id, "session.destroy")
		// Refused while the task holds work the forge lacks; it stays then.
		out, rmErr := exec.CommandContext(ctx, s.u.Bin, "--yes", "task", "rm", s.task).CombinedOutput()
		if rmErr != nil {
			err = fmt.Errorf("unibox task rm %s: %w: %s", s.task, rmErr, strings.TrimSpace(string(out)))
		}
	})
	return err
}

// wait ends the session when unibox exits in it.
func (s *rexSession) wait() {
	defer close(s.done)
	_, err := s.u.rex(context.Background(), "wait", "-s", s.id, s.block)
	select {
	case <-s.stopped:
	default:
		if err != nil {
			s.err = fmt.Errorf("the session ended: %w", err)
		} else {
			s.err = errors.New("the session ended")
		}
	}
}

// capture reads the terminal every Poll and logs the lines that are new
// on it. An agent's TUI redraws its screen, so a log line is a line that
// was not there the last time.
func (s *rexSession) capture() {
	t := time.NewTicker(s.u.Poll)
	defer t.Stop()
	seen := map[string]int{}
	for {
		select {
		case <-s.stopped:
			return
		case <-s.done:
			return
		case <-t.C:
		}
		out, err := s.u.rex(context.Background(), "capture", "-s", s.id, "-b", s.block, "--trim")
		if err != nil {
			continue
		}
		for _, l := range NewLines(seen, out) {
			select {
			case s.logs <- l:
			default:
			}
		}
	}
}

// NewLines are the lines of screen that seen did not have, each as often
// as it is there more than before; seen then holds screen's lines.
func NewLines(seen map[string]int, screen string) []string {
	now := map[string]int{}
	var fresh []string
	for _, l := range strings.Split(screen, "\n") {
		l = strings.TrimRight(l, " \r")
		if strings.TrimSpace(l) == "" {
			continue
		}
		if now[l]++; now[l] > seen[l] {
			fresh = append(fresh, l)
		}
	}
	clear(seen)
	for l, n := range now {
		seen[l] = n
	}
	return fresh
}

func (u *Unibox) rex(ctx context.Context, args ...string) (string, error) {
	out, err := exec.CommandContext(ctx, u.Rex, args...).Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			err = fmt.Errorf("%w: %s", err, strings.TrimSpace(string(ee.Stderr)))
		}
		return string(out), fmt.Errorf("rex %s: %w", args[0], err)
	}
	return string(out), nil
}
