package runner

import (
	"bufio"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/worker/acp"
)

// Unibox runs an agent as `unibox run --spec … --acp`, and drives it over
// the Agent Client Protocol: the run's prompt, then each notification, as
// turns of one session (see ADR 0012).
type Unibox struct {
	Bin string // unibox binary
	Dir string // where specs go
	// MCPURL is where agents in a sandbox reach the worker's tools.
	MCPURL string
	// Version is the worker's, told to the agent.
	Version string
	// OnForge reports whether a repository's forge has a branch; git
	// ls-remote when nil.
	OnForge func(ctx context.Context, url, branch string) (bool, error)
}

func (u *Unibox) Name() string { return "unibox" }

// UniboxSpec is the unibox.run/v1 spec of a run. Its prompt is empty: over
// ACP the worker sends it as the first turn, and picks the model. files is
// a directory copied into the task's, if any.
func UniboxSpec(spec protocol.RunSpec, files string) map[string]any {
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
	out := map[string]any{
		"kind": "unibox.run/v1", "name": TaskName(spec), "env": spec.Env, "sandbox": nil,
		"agent": nullable(spec.Agent), "model": nil, "effort": nil,
		// Removed by uniflow when the run ends, not when a session does,
		// so that an interrupted one can be resumed.
		"resume": false, "rm": false,
		"prompt": "", "repos": repos,
	}
	if files != "" {
		out["files"] = files
	}
	return out
}

// TaskName is the unibox task of a run.
func TaskName(spec protocol.RunSpec) string {
	return fmt.Sprintf("uf-%d-%d", spec.ThreadID, spec.RunID)
}

// TaskDir is the task's directory in its sandbox, where the session
// works.
func TaskDir(spec protocol.RunSpec) string { return "/work/" + TaskName(spec) }

// settle makes or takes each repository's branch as its forge has it: a
// later run of a thread whose earlier ones pushed nothing finds no branch
// to take. Where the forge cannot be asked, the control plane's guess
// stands.
func (u *Unibox) settle(ctx context.Context, spec protocol.RunSpec) protocol.RunSpec {
	onForge := u.OnForge
	if onForge == nil {
		onForge = lsRemote
	}
	spec.Repos = slices.Clone(spec.Repos)
	for i, r := range spec.Repos {
		b := r.Branch
		base := cmp.Or(b.From, b.Base)
		if base == "" {
			continue
		}
		on, err := onForge(ctx, r.URL, b.Name)
		if err != nil {
			continue
		}
		b.Create, b.From = !on, ""
		if b.Create {
			b.From = base
			// A branch made from another, a lead's, starts from the base
			// while the forge lacks that one.
			if b.Base != "" && base != b.Base {
				if there, err := onForge(ctx, r.URL, base); err == nil && !there {
					b.From = b.Base
				}
			}
		}
		spec.Repos[i].Branch = b
	}
	return spec
}

func lsRemote(ctx context.Context, url, branch string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "ls-remote", "--heads", "--", url, "refs/heads/"+branch)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)) != "", err
}

func (u *Unibox) Start(ctx context.Context, spec protocol.RunSpec, files string) (Session, error) {
	if err := os.MkdirAll(u.Dir, 0o700); err != nil {
		return nil, err
	}
	spec = u.settle(ctx, spec)
	b, err := json.MarshalIndent(UniboxSpec(spec, files), "", "  ")
	if err != nil {
		return nil, err
	}
	specFile := filepath.Join(u.Dir, fmt.Sprintf("run-%d.json", spec.RunID))
	if err := os.WriteFile(specFile, b, 0o600); err != nil {
		return nil, err
	}
	cmd := exec.Command(u.Bin, "run", "--spec", specFile, "--acp")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start unibox: %w", err)
	}
	s := &acpSession{u: u, spec: spec, cmd: cmd, specFile: specFile,
		done: make(chan struct{}), logs: make(chan string, 256), usage: make(chan protocol.Usage, 1),
		steps: make(chan string, len(protocol.Steps)),
		turns: make(chan string, 64), stopped: make(chan struct{})}
	s.conn = acp.Connect(stdout, stdin, s)
	s.turns <- spec.Prompt
	go s.lines(stderr)
	go s.wait()
	go s.drive(context.WithoutCancel(ctx))
	return s, nil
}

type acpSession struct {
	u    *Unibox
	spec protocol.RunSpec
	cmd  *exec.Cmd
	conn *acp.Conn
	// specFile is unibox's spec of the run, gone once unibox is.
	specFile string

	done     chan struct{}
	err      error
	logs     chan string
	usage    chan protocol.Usage
	steps    chan string
	turns    chan string
	stopped  chan struct{}
	stopOnce sync.Once

	mu      sync.Mutex
	session string
	inTurn  chan struct{}   // closed when the turn on ends; nil between turns
	text    strings.Builder // the agent's message, until a line ends
	total   protocol.Usage
}

// AttachCommand says how a person picks the conversation up at a
// terminal, once the run is over.
func (s *acpSession) AttachCommand() string { return s.u.Bin + " resume " + TaskName(s.spec) }

func (s *acpSession) Done() <-chan struct{}        { return s.done }
func (s *acpSession) Err() error                   { return s.err }
func (s *acpSession) Logs() <-chan string          { return s.logs }
func (s *acpSession) Usage() <-chan protocol.Usage { return s.usage }
func (s *acpSession) Steps() <-chan string         { return s.steps }

// Notify gives the agent text as its next turn, once the turn it is on
// ends.
func (s *acpSession) Notify(_ context.Context, text string) error {
	select {
	case <-s.done:
		return errors.New("the session is over")
	case s.turns <- text:
		return nil
	default:
		return errors.New("too many turns waiting")
	}
}

// EndTurn waits for the turn the agent is on, as after it calls finish:
// its usage comes as the turn ends.
func (s *acpSession) EndTurn(ctx context.Context) {
	s.mu.Lock()
	ended := s.inTurn
	s.mu.Unlock()
	if ended == nil {
		return
	}
	select {
	case <-ended:
	case <-s.done:
	case <-ctx.Done():
	}
}

func (s *acpSession) Stop(ctx context.Context) error {
	var err error
	s.stopOnce.Do(func() {
		close(s.stopped)
		s.mu.Lock()
		id := s.session
		s.mu.Unlock()
		if id != "" {
			_ = s.conn.Notify("session/cancel", acp.CancelNotification{SessionID: id})
		}
		// unibox passes the signal on to the agent in the sandbox.
		_ = s.cmd.Process.Signal(syscall.SIGTERM)
		select {
		case <-s.done:
		case <-time.After(10 * time.Second):
			_ = s.cmd.Process.Kill()
			<-s.done
		}
		// Refused while the task holds work the forge lacks; it stays then.
		out, rmErr := exec.CommandContext(ctx, s.u.Bin, "--yes", "task", "rm", TaskName(s.spec)).CombinedOutput()
		if rmErr != nil {
			err = fmt.Errorf("unibox task rm %s: %w: %s", TaskName(s.spec), rmErr, strings.TrimSpace(string(out)))
		}
	})
	return err
}

func (s *acpSession) wait() {
	err := s.cmd.Wait()
	_ = os.Remove(s.specFile)
	select {
	case <-s.stopped:
	default:
		if err != nil {
			s.err = fmt.Errorf("unibox: %w", err)
		} else {
			s.err = errors.New("the agent ended")
		}
	}
	close(s.done)
}

// lines logs what unibox and the agent say on the side: the task being
// prepared, and what went wrong.
func (s *acpSession) lines(r io.Reader) {
	sc := bufio.NewScanner(r)
	prepares := "preparing task " + TaskName(s.spec)
	for sc.Scan() {
		if sc.Text() == prepares {
			// Said once the sandbox runs.
			s.step(protocol.StepCode)
		}
		s.log("[unibox] " + sc.Text())
	}
}

// drive opens the session once unibox has the task ready, then sends the
// turns one after another.
func (s *acpSession) drive(ctx context.Context) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		select {
		case <-s.done:
		case <-s.stopped:
		}
		cancel()
	}()
	id, err := s.open(ctx)
	if err != nil {
		if ctx.Err() == nil {
			s.log("[acp] " + err.Error())
			_ = s.cmd.Process.Signal(syscall.SIGTERM)
		}
		return
	}
	s.step(protocol.StepWork)
	for {
		select {
		case <-ctx.Done():
			return
		case text := <-s.turns:
			ended := make(chan struct{})
			s.mu.Lock()
			s.inTurn = ended
			s.mu.Unlock()
			var r acp.PromptResponse
			err := s.conn.Call(ctx, "session/prompt", acp.PromptRequest{SessionID: id, Prompt: acp.Text(text)}, &r)
			s.flush()
			s.mu.Lock()
			s.inTurn = nil
			s.mu.Unlock()
			close(ended)
			if err != nil {
				if ctx.Err() == nil {
					s.log("[acp] " + err.Error())
				}
				continue
			}
			s.turnEnded(r)
		}
	}
}

// MCPServers are the MCP servers an agent's session has: uniflow's tools,
// and those the run was given, which take its job token.
func MCPServers(url string, spec protocol.RunSpec) []acp.MCPServer {
	out := []acp.MCPServer{{Type: "http", Name: "uniflow", URL: url, Headers: []acp.HTTPHeader{}}}
	for _, name := range spec.MCPServers {
		out = append(out, acp.MCPServer{Type: "http", Name: name, URL: url + "/" + name,
			Headers: []acp.HTTPHeader{{Name: "Authorization", Value: "Bearer " + spec.JobToken}}})
	}
	return out
}

func (s *acpSession) open(ctx context.Context) (string, error) {
	var init acp.InitializeResponse
	if err := s.conn.Call(ctx, "initialize", acp.InitializeRequest{ProtocolVersion: acp.ProtocolVersion,
		ClientInfo: &acp.Implementation{Name: "uniworker", Version: s.u.Version}}, &init); err != nil {
		return "", err
	}
	s.step(protocol.StepAgent)
	var ns acp.NewSessionResponse
	if err := s.conn.Call(ctx, "session/new", acp.NewSessionRequest{Cwd: TaskDir(s.spec), MCPServers: MCPServers(s.u.MCPURL, s.spec)}, &ns); err != nil {
		return "", err
	}
	s.mu.Lock()
	s.session = ns.SessionID
	s.mu.Unlock()
	for _, l := range Unoffered(ns.ConfigOptions, s.spec.Model, s.spec.Effort) {
		s.log("[uniflow] " + l)
	}
	for _, set := range Settings(ns.ConfigOptions, s.spec.Model, s.spec.Effort) {
		if err := s.conn.Call(ctx, "session/set_config_option", acp.SetConfigOptionRequest{SessionID: ns.SessionID, ConfigID: set[0], Value: set[1]}, nil); err != nil {
			s.log(fmt.Sprintf("[acp] %s %s: %v", set[0], set[1], err))
		}
	}
	return ns.SessionID, nil
}

// Settings are the config options to change for a run: the mode that
// asks nothing, as the sandbox is the boundary, and the model and effort
// asked for, where the agent offers them.
func Settings(options []acp.ConfigOption, model, effort string) [][2]string {
	var out [][2]string
	for _, o := range options {
		values := o.Values()
		pick := func(want ...string) {
			for _, w := range want {
				if w != "" && slices.Contains(values, w) {
					if w != o.CurrentValue {
						out = append(out, [2]string{o.ID, w})
					}
					return
				}
			}
		}
		switch {
		case o.ID == "mode":
			pick("bypassPermissions", "agent-full-access", "https://agentclientprotocol.com/protocol/session-modes#autopilot")
		case o.ID == "allow_all":
			pick("on")
		case o.ID == acp.ModelOption:
			pick(model)
		case slices.Contains(acp.EffortOptions, o.ID):
			pick(effort)
		}
	}
	return out
}

// Unoffered says which of the model and effort asked for the agent does
// not offer, so that the run says it goes on with the agent's own.
func Unoffered(options []acp.ConfigOption, model, effort string) []string {
	var out []string
	check := func(what, want string, ids ...string) {
		if want == "" {
			return
		}
		for _, o := range options {
			if slices.Contains(ids, o.ID) {
				if !slices.Contains(o.Values(), want) {
					out = append(out, fmt.Sprintf("%s %s is not one the agent offers (%s); it runs with %s", what, want, strings.Join(o.Values(), ", "), o.CurrentValue))
				}
				return
			}
		}
		out = append(out, fmt.Sprintf("the agent offers no choice of %s; %s is not used", what, want))
	}
	check("model", model, acp.ModelOption)
	check("effort", effort, acp.EffortOptions...)
	return out
}

// Update takes what the agent says as it works.
func (s *acpSession) Update(n acp.SessionNotification) {
	u := n.Update
	switch u.Kind {
	case acp.UpdateAgentMessage:
		if u.Content == nil || u.Content.Type != "text" {
			return
		}
		s.mu.Lock()
		s.text.WriteString(u.Content.Text)
		text := s.text.String()
		i := strings.LastIndexByte(text, '\n')
		if i >= 0 {
			s.text.Reset()
			s.text.WriteString(text[i+1:])
		}
		s.mu.Unlock()
		if i >= 0 {
			for _, l := range strings.Split(text[:i], "\n") {
				s.log(l)
			}
		}
	case acp.UpdateToolCall:
		s.flush()
		s.log("[tool] " + u.Title)
	case acp.UpdateUsage:
		s.mu.Lock()
		s.total.ContextUsed, s.total.ContextSize = u.Used, u.Size
		if s.total.ContextStart == 0 {
			s.total.ContextStart = u.Used
		}
		if u.Cost != nil {
			s.total.Cost, s.total.Currency = u.Cost.Amount, u.Cost.Currency
		}
		total := s.total
		s.mu.Unlock()
		s.report(total)
	}
}

// Permission allows what the agent asks: the sandbox is the boundary.
func (s *acpSession) Permission(r acp.PermissionRequest) acp.PermissionOutcome { return r.Allow() }

func (s *acpSession) turnEnded(r acp.PromptResponse) {
	s.mu.Lock()
	s.total.Turns++
	if u := r.Usage; u != nil {
		s.total.InputTokens += u.InputTokens
		s.total.OutputTokens += u.OutputTokens
		s.total.CachedReadTokens += u.CachedReadTokens
		s.total.CachedWriteTokens += u.CachedWriteTokens
		s.total.ThoughtTokens += u.ThoughtTokens
	}
	total := s.total
	s.mu.Unlock()
	s.log("[turn] " + r.StopReason)
	s.report(total)
}

// flush logs what the agent said that has not ended in a newline.
func (s *acpSession) flush() {
	s.mu.Lock()
	rest := s.text.String()
	s.text.Reset()
	s.mu.Unlock()
	if strings.TrimSpace(rest) != "" {
		s.log(rest)
	}
}

func (s *acpSession) step(name string) {
	select {
	case s.steps <- name:
	default:
	}
}

func (s *acpSession) log(l string) {
	select {
	case s.logs <- l:
	default:
	}
}

// report hands on the latest usage; an older one still waiting goes.
func (s *acpSession) report(u protocol.Usage) {
	s.mu.Lock()
	defer s.mu.Unlock()
	select {
	case <-s.usage:
	default:
	}
	s.usage <- u
}
