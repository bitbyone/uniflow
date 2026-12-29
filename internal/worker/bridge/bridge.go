// Package bridge connects a worker to the control plane: it registers,
// takes the settings the person gives it, sends heartbeats, runs what it is
// given and carries the agents' tool calls.
package bridge

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/worker/machine"
	"github.com/bitbyone/uniflow/internal/worker/metrics"
	"github.com/bitbyone/uniflow/internal/worker/offers"
	"github.com/bitbyone/uniflow/internal/worker/runner"
	"github.com/bitbyone/uniflow/internal/worker/signin"
	"github.com/bitbyone/uniflow/internal/worker/toolserver"
)

// Identity is what a worker keeps of itself; everything else comes from
// the control plane.
type Identity struct {
	ServerURL string // http(s)://host:port of the control plane
	WorkerID  string
	Secret    string
	Hostname  string
	Version   string
}

// turnGrace is how long an agent that finished has to end its turn.
const turnGrace = 30 * time.Second

// notifyText is the agent's next turn when messages arrive from a server
// too old to say it itself.
const notifyText = "[uniflow] You have new messages from the person. Call the read_messages tool."

// machineEvery is how often the machine is looked at again: the person
// sets up envs on it now and then.
const machineEvery = time.Minute

type Bridge struct {
	id    Identity
	dir   string
	tools *toolserver.Server
	log   *slog.Logger
	// Machine finds what the machine has for runs; unibox by default.
	Machine func(ctx context.Context) protocol.Machine
	// Tokens keeps the tokens the control plane hands out, SignIns signs
	// the agents in; unibox and sbx by default.
	Tokens  TokenKeeper
	SignIns signin.Sandboxes
	// Offers asks an agent what it offers a run; sbx by default.
	Offers OfferAsker
	// Read reads a file in a sandbox, Write writes one; sbx by default.
	Read  func(ctx context.Context, sandbox, path string) ([]byte, error)
	Write func(ctx context.Context, sandbox, path string, data []byte) error

	mu       sync.Mutex
	conn     *websocket.Conn
	settings *protocol.WorkerSettings // nil until the control plane sends them
	runner   runner.Runner
	mcp      *mcpServer
	runs     map[int64]*run
	calls    map[string]chan protocol.ToolResult
	seq      atomic.Int64

	foundMu sync.Mutex
	found   protocol.Machine
	foundAt time.Time

	tokenMu   sync.Mutex                                 // one token kept at a time
	setupMu   sync.Mutex                                 // guards what follows
	tokens    map[string]string                          // version of each token kept, by key
	signIns   map[string]map[string]protocol.SignIn      // by env and agent, as last looked at
	checkedAt map[string]time.Time                       // when each env's were
	offers    map[string]map[string]protocol.AgentOffers // by env and agent, as last asked
	sessions  map[string]*signin.Session                 // sign-ins going on, by id
}

type mcpServer struct {
	listen string // as the settings say it
	addr   string // as it is bound
	srv    *http.Server
}

type run struct {
	spec    protocol.RunSpec
	session runner.Session
}

// New makes a bridge for a registered worker; dir is where runs keep
// their files.
func New(id Identity, dir string, log *slog.Logger) *Bridge {
	finder := machine.Finder{Unibox: "unibox"}
	b := &Bridge{id: id, dir: dir, log: log, runs: map[int64]*run{}, calls: map[string]chan protocol.ToolResult{},
		Machine: finder.Find, Tokens: finder, SignIns: signin.Sandboxes{SBX: "sbx"}, Offers: offers.Sandboxes{SBX: "sbx", Version: id.Version}, Read: sandboxFile, Write: writeSandboxFile,
		signIns: map[string]map[string]protocol.SignIn{}, checkedAt: map[string]time.Time{}, sessions: map[string]*signin.Session{}}
	b.tools = toolserver.New(b, id.Version)
	b.loadTokens()
	b.loadKept()
	return b
}

// Register announces a worker to the control plane; the person approves
// it in the web UI.
func Register(ctx context.Context, serverURL string, r protocol.Register) error {
	body, _ := json.Marshal(r)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(serverURL, "/")+protocol.RegisterPath, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("control plane at %s: %w", serverURL, err)
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 {
		var e struct{ Error string }
		_ = json.NewDecoder(res.Body).Decode(&e)
		return fmt.Errorf("control plane refused: %s: %s", res.Status, e.Error)
	}
	return nil
}

// Run keeps the worker connected until ctx ends, reconnecting with backoff.
func (b *Bridge) Run(ctx context.Context) {
	backoff := time.Second
	for ctx.Err() == nil {
		start := time.Now()
		err := b.session(ctx)
		if ctx.Err() != nil {
			return
		}
		if time.Since(start) > time.Minute {
			backoff = time.Second
		}
		b.log.Warn("disconnected from server", "err", err, "retry_in", backoff)
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		backoff = min(backoff*2, 30*time.Second)
	}
}

func (b *Bridge) session(ctx context.Context) error {
	url := "ws" + strings.TrimPrefix(strings.TrimRight(b.id.ServerURL, "/"), "http") + protocol.ConnectPath
	//nolint:bodyclose // coder/websocket owns the upgraded response
	conn, res, err := websocket.Dial(ctx, url, &websocket.DialOptions{
		HTTPHeader: http.Header{"Authorization": {"Bearer " + b.id.WorkerID + ":" + b.id.Secret}},
	})
	if res != nil && res.StatusCode == http.StatusUnauthorized {
		return errors.New("the control plane does not know this worker: register it again (uniworker register)")
	}
	if err != nil {
		return err
	}
	conn.SetReadLimit(4 << 20)
	defer func() { _ = conn.CloseNow() }()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	b.mu.Lock()
	b.conn = conn
	b.mu.Unlock()
	defer func() {
		b.mu.Lock()
		b.conn = nil
		b.mu.Unlock()
	}()

	hello := protocol.Hello{
		ProtocolVersion: protocol.Version, WorkerID: b.id.WorkerID, Hostname: b.id.Hostname,
		Version: b.id.Version, RunningRuns: b.runIDs(), Machine: b.machine(ctx, true),
	}
	if err := b.send(ctx, protocol.TypeHello, hello); err != nil {
		return err
	}
	b.log.Info("connected to the control plane", "url", b.id.ServerURL)
	go b.heartbeats(ctx)
	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			return err
		}
		var env protocol.Envelope
		if err := json.Unmarshal(data, &env); err != nil {
			b.log.Warn("bad frame", "err", err)
			continue
		}
		if err := b.handle(ctx, env); err != nil {
			b.log.Warn("server message", "type", env.Type, "err", err)
		}
	}
}

func (b *Bridge) heartbeats(ctx context.Context) {
	for {
		hb := protocol.Heartbeat{Metrics: metrics.Read(ctx, "/"), RunningRuns: b.runIDs(), Machine: b.machine(ctx, false)}
		if err := b.send(ctx, protocol.TypeHeartbeat, hb); err != nil {
			return
		}
		every := 10 * time.Second
		b.mu.Lock()
		if b.settings != nil && b.settings.HeartbeatSeconds > 0 {
			every = time.Duration(b.settings.HeartbeatSeconds) * time.Second
		}
		b.mu.Unlock()
		select {
		case <-ctx.Done():
			return
		case <-time.After(every):
		}
	}
}

// machine is what the machine has for runs, looked at again when fresh
// says so or the last look is old.
func (b *Bridge) machine(ctx context.Context, fresh bool) protocol.Machine {
	b.foundMu.Lock()
	looked := fresh || time.Since(b.foundAt) > machineEvery
	if looked {
		b.found, b.foundAt = b.Machine(ctx), time.Now()
	}
	found := b.found
	b.foundMu.Unlock()
	if looked {
		b.recheck(context.WithoutCancel(ctx), found)
	}
	return b.withSetup(found)
}

// configure takes the settings the person gave this worker: the MCP
// endpoint moves when its address changed, and new runs use the runner
// they name. Runs already going keep theirs.
func (b *Bridge) configure(s protocol.WorkerSettings) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.mcp == nil || b.mcp.listen != s.MCPListen {
		servers, err := b.proxyMCP()
		if err != nil {
			return err
		}
		ln, err := net.Listen("tcp", s.MCPListen)
		if err != nil {
			return fmt.Errorf("MCP endpoint on %s: %w", s.MCPListen, err)
		}
		if b.mcp != nil {
			_ = b.mcp.srv.Close()
		}
		mux := http.NewServeMux()
		mux.Handle("/mcp", b.tools.Handler())
		mux.Handle("/mcp/{server}", servers)
		srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
		go func() { _ = srv.Serve(ln) }()
		b.mcp = &mcpServer{listen: s.MCPListen, addr: ln.Addr().String(), srv: srv}
		b.log.Info("agent tools (MCP) listening", "addr", b.mcp.addr)
	}
	r, err := runner.New(s, "http://"+b.mcp.addr+"/mcp", b.dir)
	if err != nil {
		return err
	}
	b.runner, b.settings = r, &s
	b.log.Info("settings from the control plane", "runner", s.Runner, "slots", s.Slots)
	return nil
}

// Close stops the MCP endpoint.
func (b *Bridge) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.mcp != nil {
		_ = b.mcp.srv.Close()
	}
}

func (b *Bridge) handle(ctx context.Context, env protocol.Envelope) error {
	switch env.Type {
	case protocol.TypeWelcome:
		var v protocol.Welcome
		if err := json.Unmarshal(env.Payload, &v); err != nil {
			return err
		}
		if !v.Approved {
			b.log.Warn("waiting for approval: approve this worker in the web UI (Workers)", "worker", v.WorkerID)
		}
	case protocol.TypeConfigure:
		var v protocol.Configure
		if err := json.Unmarshal(env.Payload, &v); err != nil {
			return err
		}
		return b.configure(v.Settings)
	case protocol.TypeStartRun:
		var v protocol.StartRun
		if err := json.Unmarshal(env.Payload, &v); err != nil {
			return err
		}
		go b.start(ctx, v.Run)
	case protocol.TypeStopRun:
		var v protocol.StopRun
		if err := json.Unmarshal(env.Payload, &v); err != nil {
			return err
		}
		go b.stop(v.RunID, v.Reason)
	case protocol.TypeToolResult:
		var v protocol.ToolResult
		if err := json.Unmarshal(env.Payload, &v); err != nil {
			return err
		}
		b.mu.Lock()
		ch, ok := b.calls[v.CallID]
		b.mu.Unlock()
		if ok {
			ch <- v
		}
	case protocol.TypeDeliverMessage:
		var v protocol.DeliverMessage
		if err := json.Unmarshal(env.Payload, &v); err != nil {
			return err
		}
		r := b.get(v.RunID)
		if r == nil {
			return fmt.Errorf("deliver to run %d, which is not here", v.RunID)
		}
		return r.session.Notify(ctx, cmp.Or(v.Text, notifyText))
	default:
		if ok, err := b.handleSetup(ctx, env); ok {
			return err
		}
		return fmt.Errorf("unknown message type %q", env.Type)
	}
	return nil
}

func (b *Bridge) start(ctx context.Context, spec protocol.RunSpec) {
	log := b.log.With("run", spec.RunID, "thread", spec.ThreadID)
	b.tools.Allow(spec.JobToken, spec.RunID)
	// Registered before the agent starts, so its first tool call finds it.
	r := &run{spec: spec}
	b.mu.Lock()
	b.runs[spec.RunID] = r
	rn := b.runner
	b.mu.Unlock()
	var session runner.Session
	err := errors.New("this worker has no settings yet")
	if rn != nil {
		var files string
		if files, err = b.fetchFiles(ctx, spec); err == nil {
			if files != "" {
				defer os.RemoveAll(files)
			}
			session, err = rn.Start(context.WithoutCancel(ctx), spec, files)
		}
	}
	if err != nil {
		log.Error("start run", "err", err)
		b.forget(spec)
		b.sendLater(protocol.TypeRunFinished, protocol.RunFinished{RunID: spec.RunID, Outcome: protocol.OutcomeFailed, Error: err.Error()})
		b.recheckAfter(ctx, spec)
		return
	}
	b.mu.Lock()
	r.session = session
	b.mu.Unlock()
	log.Info("run started", "attach", session.AttachCommand())
	started := protocol.RunStarted{RunID: spec.RunID, AttachCommand: session.AttachCommand()}
	if session.Steps() != nil {
		started.Step = protocol.StepSandbox
	}
	b.sendLater(protocol.TypeRunStarted, started)
	go b.forwardLogs(spec.RunID, session)
	<-session.Done()
	err = session.Err()
	b.forget(spec)
	f := protocol.RunFinished{RunID: spec.RunID, Outcome: protocol.OutcomeStopped}
	if err != nil {
		f.Outcome, f.Error = protocol.OutcomeFailed, err.Error()
	}
	log.Info("run ended", "outcome", f.Outcome, "err", err)
	b.sendLater(protocol.TypeRunFinished, f)
	if err != nil {
		b.recheckAfter(ctx, spec)
	}
}

// recheckAfter looks again at whether the env's agents are signed in once
// a run failed: a sign-in that ran out shows where it broke something,
// without starting sandboxes to find out.
func (b *Bridge) recheckAfter(ctx context.Context, spec protocol.RunSpec) {
	if spec.Env != "" {
		go b.checkSignIns(context.WithoutCancel(ctx), spec.Env, true)
	}
}

func (b *Bridge) stop(runID int64, reason string) {
	r := b.get(runID)
	if r == nil || r.session == nil {
		return
	}
	b.log.Info("stopping run", "run", runID, "reason", reason)
	if t, ok := r.session.(runner.TurnEnder); ok && reason == "finished" {
		// The agent finished; its last turn ends shortly, saying what it
		// used.
		ctx, cancel := context.WithTimeout(context.Background(), turnGrace)
		t.EndTurn(ctx)
		cancel()
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := r.session.Stop(ctx); err != nil {
		b.log.Warn("stop run", "run", runID, "err", err)
	}
}

// forwardLogs passes a run's log, steps and usage on to the control plane.
func (b *Bridge) forwardLogs(runID int64, s runner.Session) {
	var batch []string
	flush := func() {
		if len(batch) > 0 {
			b.sendLater(protocol.TypeRunLog, protocol.RunLog{RunID: runID, Lines: batch})
			batch = nil
		}
	}
	t := time.NewTicker(500 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case l := <-s.Logs():
			batch = append(batch, l)
			if len(batch) >= 100 {
				flush()
			}
		case step := <-s.Steps():
			b.sendLater(protocol.TypeRunStep, protocol.RunStep{RunID: runID, Step: step})
		case u := <-s.Usage():
			b.sendLater(protocol.TypeRunUsage, protocol.RunUsage{RunID: runID, Usage: u})
		case <-t.C:
			flush()
		case <-s.Done():
			flush()
			return
		}
	}
}

// Call forwards an agent's tool call and waits for the server's answer,
// across reconnects; it gives up only when the agent does.
func (b *Bridge) Call(ctx context.Context, runID int64, tool string, args json.RawMessage) (string, error) {
	id := strconv.FormatInt(runID, 10) + "-" + strconv.FormatInt(b.seq.Add(1), 10)
	ch := make(chan protocol.ToolResult, 1)
	b.mu.Lock()
	b.calls[id] = ch
	b.mu.Unlock()
	defer func() {
		b.mu.Lock()
		delete(b.calls, id)
		b.mu.Unlock()
	}()
	if err := b.send(ctx, protocol.TypeToolCall, protocol.ToolCall{CallID: id, RunID: runID, Tool: tool, Args: args}); err != nil {
		return "", fmt.Errorf("uniflow server unreachable: %w", err)
	}
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case res := <-ch:
		if res.Error != "" {
			return "", fmt.Errorf("%s", res.Error)
		}
		return res.Text, nil
	}
}

func (b *Bridge) send(ctx context.Context, typ string, payload any) error {
	data, err := protocol.Encode(typ, payload)
	if err != nil {
		return err
	}
	b.mu.Lock()
	conn := b.conn
	b.mu.Unlock()
	if conn == nil {
		return fmt.Errorf("not connected")
	}
	// coder/websocket allows concurrent writers.
	return conn.Write(ctx, websocket.MessageText, data)
}

// sendLater sends a report that must not get lost to a short disconnect.
func (b *Bridge) sendLater(typ string, payload any) {
	go func() {
		for i := range 30 {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			err := b.send(ctx, typ, payload)
			cancel()
			if err == nil {
				return
			}
			time.Sleep(time.Duration(i+1) * 200 * time.Millisecond)
		}
		b.log.Error("report lost", "type", typ)
	}()
}

func (b *Bridge) get(runID int64) *run {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.runs[runID]
}

func (b *Bridge) forget(spec protocol.RunSpec) {
	b.tools.Revoke(spec.JobToken)
	b.mu.Lock()
	delete(b.runs, spec.RunID)
	b.mu.Unlock()
}

func (b *Bridge) runIDs() []int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	ids := make([]int64, 0, len(b.runs))
	for id := range b.runs {
		ids = append(ids, id)
	}
	return ids
}
