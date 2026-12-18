// Package bridge connects a worker to the server: it registers, sends
// heartbeats, runs what it is given and carries the agents' tool calls.
package bridge

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/worker/metrics"
	"github.com/bitbyone/uniflow/internal/worker/runner"
	"github.com/bitbyone/uniflow/internal/worker/toolserver"
)

type Config struct {
	ServerURL string // ws(s)://host/api/workers/connect
	Token     string
	Hello     protocol.Hello
	Heartbeat time.Duration
	// NotifyText is typed into an agent's session when messages arrive.
	NotifyText string
}

type Bridge struct {
	cfg    Config
	runner runner.Runner
	tools  *toolserver.Server
	log    *slog.Logger

	mu    sync.Mutex
	conn  *websocket.Conn
	runs  map[int64]*run
	calls map[string]chan protocol.ToolResult
	seq   atomic.Int64
}

type run struct {
	spec    protocol.RunSpec
	session runner.Session
}

func New(cfg Config, r runner.Runner, log *slog.Logger) *Bridge {
	if cfg.Heartbeat == 0 {
		cfg.Heartbeat = 10 * time.Second
	}
	if cfg.NotifyText == "" {
		cfg.NotifyText = "[uniflow] You have new messages from the person. Call the read_messages tool."
	}
	b := &Bridge{cfg: cfg, runner: r, log: log, runs: map[int64]*run{}, calls: map[string]chan protocol.ToolResult{}}
	b.tools = toolserver.New(b, cfg.Hello.Version)
	return b
}

// Tools is the MCP endpoint agents call.
func (b *Bridge) Tools() http.Handler { return b.tools.Handler() }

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
	//nolint:bodyclose // coder/websocket owns the upgraded response
	conn, _, err := websocket.Dial(ctx, b.cfg.ServerURL, &websocket.DialOptions{
		HTTPHeader: http.Header{"Authorization": {"Bearer " + b.cfg.Token}},
	})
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

	hello := b.cfg.Hello
	hello.ProtocolVersion = protocol.Version
	hello.Runner = b.runner.Name()
	hello.RunningRuns = b.runIDs()
	if err := b.send(ctx, protocol.TypeHello, hello); err != nil {
		return err
	}
	b.log.Info("connected to server", "url", b.cfg.ServerURL)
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
	t := time.NewTicker(b.cfg.Heartbeat)
	defer t.Stop()
	for {
		hb := protocol.Heartbeat{Metrics: metrics.Read(ctx, "/"), RunningRuns: b.runIDs()}
		if err := b.send(ctx, protocol.TypeHeartbeat, hb); err != nil {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

func (b *Bridge) handle(ctx context.Context, env protocol.Envelope) error {
	switch env.Type {
	case protocol.TypeWelcome:
		return nil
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
		return r.session.Notify(ctx, b.cfg.NotifyText)
	default:
		return fmt.Errorf("unknown message type %q", env.Type)
	}
	return nil
}

func (b *Bridge) start(ctx context.Context, spec protocol.RunSpec) {
	log := b.log.With("run", spec.RunID, "task", spec.TaskID)
	b.tools.Allow(spec.JobToken, spec.RunID)
	// Registered before the agent starts, so its first tool call finds it.
	r := &run{spec: spec}
	b.mu.Lock()
	b.runs[spec.RunID] = r
	b.mu.Unlock()
	session, err := b.runner.Start(context.WithoutCancel(ctx), spec)
	if err != nil {
		log.Error("start run", "err", err)
		b.forget(spec)
		b.sendLater(protocol.TypeRunFinished, protocol.RunFinished{RunID: spec.RunID, Outcome: protocol.OutcomeFailed, Error: err.Error()})
		return
	}
	b.mu.Lock()
	r.session = session
	b.mu.Unlock()
	log.Info("run started", "attach", session.AttachCommand())
	b.sendLater(protocol.TypeRunStarted, protocol.RunStarted{RunID: spec.RunID, AttachCommand: session.AttachCommand()})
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
}

func (b *Bridge) stop(runID int64, reason string) {
	r := b.get(runID)
	if r == nil || r.session == nil {
		return
	}
	b.log.Info("stopping run", "run", runID, "reason", reason)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := r.session.Stop(ctx); err != nil {
		b.log.Warn("stop run", "run", runID, "err", err)
	}
}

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
