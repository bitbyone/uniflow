// Package signin signs the agents of a machine's sandboxes in to their
// providers, for a person who is not at the machine: it says whether each
// agent is signed in, and runs an agent's own sign-in in a terminal of its
// own, whose output goes to the person and whose input comes from them.
// What an agent signs in with stays in the sandbox, or in sbx's store; it
// passes through here only as the person types it.
package signin

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/creack/pty"
)

// Agent is how an agent signs in: Status exits 0 when it is, and Login
// signs it in, printing an address to open and asking for a code, as
// each does away from a browser; both run in the sandbox. An agent that
// takes a token instead names its service in Token.
type Agent struct {
	Status string
	Login  string
	Token  string
}

// Agents are the agents whose sign-in is known.
var Agents = map[string]Agent{
	"claude": {Status: `claude auth status --json | grep -q '"loggedIn": *true'`, Login: "claude auth login"},
	"agy":    {Status: "agy login --status", Login: "agy login --no-browser"},
	"codex":  {Status: "codex login status", Login: "codex login --device-auth"},
	// copilot takes a fine-grained token with Copilot Requests, which sbx
	// keeps; a device sign-in would stay in the sandbox, lost at a
	// recreate.
	"copilot": {Token: "copilot"},
}

// Timeout is how long a sign-in may wait for the person.
const Timeout = 15 * time.Minute

// Sandboxes runs commands in sbx's sandboxes.
type Sandboxes struct {
	SBX string // the sbx binary
}

// Check says for each agent that has a status command whether it is
// signed in, in one command run in the sandbox, which starts it.
func (s Sandboxes) Check(ctx context.Context, sandbox string, agents []string) (map[string]bool, error) {
	var script strings.Builder
	asked := []string{}
	for _, a := range agents {
		if Agents[a].Status == "" {
			continue
		}
		asked = append(asked, a)
		fmt.Fprintf(&script, "if (%s) >/dev/null 2>&1; then echo '%s=1'; else echo '%s=0'; fi\n", Agents[a].Status, a, a)
	}
	if len(asked) == 0 {
		return map[string]bool{}, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, s.SBX, "exec", sandbox, "--", "sh", "-lc", script.String()).Output()
	if err != nil {
		return nil, fmt.Errorf("sbx exec in %s: %w", sandbox, err)
	}
	got := map[string]bool{}
	sc := bufio.NewScanner(strings.NewReader(string(out)))
	for sc.Scan() {
		if a, v, ok := strings.Cut(strings.TrimSpace(sc.Text()), "="); ok {
			got[a] = v == "1"
		}
	}
	for _, a := range asked {
		if _, ok := got[a]; !ok {
			return nil, fmt.Errorf("no answer for %s from sandbox %s", a, sandbox)
		}
	}
	return got, nil
}

// Session is an agent's sign-in running in a terminal of its own.
type Session struct {
	cmd    *exec.Cmd
	tty    *os.File
	output chan string
	done   chan struct{}
	err    error
	once   sync.Once
}

// Start runs an agent's sign-in in the sandbox. The terminal is wide, so
// that the address it prints is not broken over lines.
func (s Sandboxes) Start(ctx context.Context, sandbox, agent string) (*Session, error) {
	a := Agents[agent]
	if a.Login == "" {
		if a.Token != "" {
			return nil, fmt.Errorf("%s signs in with the %s token; set it under Tokens", agent, a.Token)
		}
		return nil, fmt.Errorf("uniflow does not know how %s signs in", agent)
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), Timeout)
	cmd := exec.CommandContext(ctx, s.SBX, "exec", "-it", "-e", "NO_COLOR=1", sandbox, "--", "sh", "-lc", a.Login)
	cmd.Env = append(os.Environ(), "TERM=xterm-256color")
	tty, err := pty.StartWithSize(cmd, &pty.Winsize{Rows: 50, Cols: 400})
	if err != nil {
		cancel()
		return nil, fmt.Errorf("start the %s sign-in: %w", agent, err)
	}
	ss := &Session{cmd: cmd, tty: tty, output: make(chan string, 64), done: make(chan struct{})}
	go func() {
		defer cancel()
		buf := make([]byte, 4096)
		for {
			n, err := tty.Read(buf)
			if n > 0 {
				ss.output <- string(buf[:n])
			}
			if err != nil {
				break
			}
		}
		err := cmd.Wait()
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			err = fmt.Errorf("the sign-in waited %s for you and gave up", Timeout)
		}
		ss.err = err
		_ = tty.Close()
		close(ss.output)
		close(ss.done)
	}()
	return ss, nil
}

// Output is what the sign-in prints; it closes when the sign-in ends.
func (s *Session) Output() <-chan string { return s.output }

// Done closes when the sign-in ended; Err says how.
func (s *Session) Done() <-chan struct{} { return s.done }

func (s *Session) Err() error {
	<-s.done
	return s.err
}

// Type types a line into the sign-in, as the person pressing enter.
func (s *Session) Type(text string) error {
	_, err := io.WriteString(s.tty, strings.TrimRight(text, "\r\n")+"\r")
	return err
}

// Stop ends the sign-in.
func (s *Session) Stop() {
	s.once.Do(func() {
		if s.cmd.Process != nil {
			_ = s.cmd.Process.Kill()
		}
	})
}
