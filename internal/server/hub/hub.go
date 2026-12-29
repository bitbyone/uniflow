// Package hub holds the WebSocket connections of workers: it passes what
// they report to the domain and implements runs.Gateway to reach them.
package hub

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core"
)

// Handler is the domain side of the hub: what workers report goes there.
// Implemented by runs.Service.
type Handler interface {
	// AuthenticateWorker checks a worker's credential and says whether
	// the person approved it.
	AuthenticateWorker(ctx context.Context, id, secret string) (approved bool, err error)
	WorkerHello(ctx context.Context, h protocol.Hello) error
	WorkerGone(ctx context.Context, workerID string) error
	WorkerHeartbeat(ctx context.Context, workerID string, hb protocol.Heartbeat) error
	RunStarted(ctx context.Context, workerID string, s protocol.RunStarted) error
	RunStep(ctx context.Context, workerID string, s protocol.RunStep) error
	RunLog(ctx context.Context, workerID string, l protocol.RunLog) error
	RunUsage(ctx context.Context, workerID string, u protocol.RunUsage) error
	RunFinished(ctx context.Context, workerID string, f protocol.RunFinished) error
	ToolCall(ctx context.Context, workerID string, c protocol.ToolCall) (*protocol.ToolResult, error)
}

// Setup is the domain side of setting machines up: what workers report
// of the tokens and sign-ins the person gives them. Implemented by
// fleet.Service.
type Setup interface {
	TokenKept(ctx context.Context, workerID string, k protocol.TokenKept) error
	SignInOutput(ctx context.Context, workerID string, o protocol.SignInOutput) error
	SignInEnded(ctx context.Context, workerID string, e protocol.SignInEnded) error
}

type Hub struct {
	log     *slog.Logger
	handler Handler
	setup   Setup

	mu    sync.Mutex
	conns map[string]*conn
}

func New(log *slog.Logger) *Hub {
	return &Hub{log: log, conns: map[string]*conn{}}
}

// SetHandler connects the domain; wired once at start.
func (h *Hub) SetHandler(hd Handler, setup Setup) { h.handler, h.setup = hd, setup }

type conn struct {
	ws *websocket.Conn
	mu sync.Mutex // one writer at a time
}

func (c *conn) send(ctx context.Context, typ string, payload any) error {
	b, err := protocol.Encode(typ, payload)
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.ws.Write(ctx, websocket.MessageText, b)
}

// ServeHTTP accepts a registered worker's connection: GET with
// "Bearer <id>:<secret>", then hello, then messages until it goes.
func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	cred, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	workerID, secret, _ := strings.Cut(cred, ":")
	approved, err := h.handler.AuthenticateWorker(r.Context(), workerID, secret)
	if errors.Is(err, core.ErrNotFound) {
		http.Error(w, "unknown worker: register it first", http.StatusUnauthorized)
		return
	}
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	ws, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	ws.SetReadLimit(protocol.MaxFrame)
	ctx := r.Context()
	c := &conn{ws: ws}
	id, err := h.hello(ctx, c, workerID, approved)
	if err != nil {
		h.log.Warn("worker hello", "err", err)
		ws.Close(websocket.StatusPolicyViolation, err.Error())
		return
	}
	defer h.gone(id, c)
	h.log.Info("worker connected", "worker", id)
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go h.watch(ctx, id, ws)
	for {
		_, b, err := ws.Read(ctx)
		if err != nil {
			h.log.Info("worker disconnected", "worker", id, "err", err)
			return
		}
		var env protocol.Envelope
		if err := json.Unmarshal(b, &env); err != nil {
			h.log.Warn("bad frame", "worker", id, "err", err)
			continue
		}
		if err := h.handle(ctx, id, c, env); err != nil {
			h.log.Warn("worker message", "worker", id, "type", env.Type, "err", err)
		}
	}
}

const (
	pingEvery = 20 * time.Second
	pingWait  = 20 * time.Second
)

// watch drops a connection whose worker no longer answers: a machine that
// lost its network or its power never says it is gone.
func (h *Hub) watch(ctx context.Context, id string, ws *websocket.Conn) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(pingEvery):
		}
		wait, cancel := context.WithTimeout(ctx, pingWait)
		err := ws.Ping(wait)
		cancel()
		if err != nil && ctx.Err() == nil {
			h.log.Warn("worker does not answer", "worker", id, "err", err)
			_ = ws.CloseNow()
			return
		}
	}
}

func (h *Hub) hello(ctx context.Context, c *conn, workerID string, approved bool) (string, error) {
	_, b, err := c.ws.Read(ctx)
	if err != nil {
		return "", err
	}
	var env protocol.Envelope
	var hello protocol.Hello
	if err := json.Unmarshal(b, &env); err != nil || env.Type != protocol.TypeHello {
		return "", fmt.Errorf("expected hello")
	}
	if err := json.Unmarshal(env.Payload, &hello); err != nil {
		return "", err
	}
	if hello.ProtocolVersion != protocol.Version {
		return "", fmt.Errorf("worker speaks protocol %d, server %d", hello.ProtocolVersion, protocol.Version)
	}
	if hello.WorkerID != workerID {
		return "", fmt.Errorf("hello from %q on the credential of %q", hello.WorkerID, workerID)
	}
	h.mu.Lock()
	if old, ok := h.conns[hello.WorkerID]; ok {
		old.ws.Close(websocket.StatusPolicyViolation, "replaced by a new connection")
	}
	h.conns[hello.WorkerID] = c
	h.mu.Unlock()
	if err := c.send(ctx, protocol.TypeWelcome, protocol.Welcome{WorkerID: hello.WorkerID, Approved: approved}); err != nil {
		return "", err
	}
	return hello.WorkerID, h.handler.WorkerHello(ctx, hello)
}

func (h *Hub) gone(id string, c *conn) {
	h.mu.Lock()
	current := h.conns[id] == c
	if current {
		delete(h.conns, id)
	}
	h.mu.Unlock()
	if current {
		if err := h.handler.WorkerGone(context.Background(), id); err != nil {
			h.log.Warn("worker gone", "worker", id, "err", err)
		}
	}
}

func (h *Hub) handle(ctx context.Context, id string, c *conn, env protocol.Envelope) error {
	switch env.Type {
	case protocol.TypeHeartbeat:
		return decodeThen(env, func(v protocol.Heartbeat) error { return h.handler.WorkerHeartbeat(ctx, id, v) })
	case protocol.TypeRunStarted:
		return decodeThen(env, func(v protocol.RunStarted) error { return h.handler.RunStarted(ctx, id, v) })
	case protocol.TypeRunStep:
		return decodeThen(env, func(v protocol.RunStep) error { return h.handler.RunStep(ctx, id, v) })
	case protocol.TypeRunLog:
		return decodeThen(env, func(v protocol.RunLog) error { return h.handler.RunLog(ctx, id, v) })
	case protocol.TypeRunUsage:
		return decodeThen(env, func(v protocol.RunUsage) error { return h.handler.RunUsage(ctx, id, v) })
	case protocol.TypeRunFinished:
		return decodeThen(env, func(v protocol.RunFinished) error { return h.handler.RunFinished(ctx, id, v) })
	case protocol.TypeTokenKept:
		return decodeThen(env, func(v protocol.TokenKept) error { return h.setup.TokenKept(ctx, id, v) })
	case protocol.TypeSignInOut:
		return decodeThen(env, func(v protocol.SignInOutput) error { return h.setup.SignInOutput(ctx, id, v) })
	case protocol.TypeSignInEnded:
		return decodeThen(env, func(v protocol.SignInEnded) error { return h.setup.SignInEnded(ctx, id, v) })
	case protocol.TypeToolCall:
		return decodeThen(env, func(v protocol.ToolCall) error {
			// A tool call may take a while (rendering); the read loop goes on.
			go h.toolCall(ctx, id, c, v)
			return nil
		})
	}
	return fmt.Errorf("unknown message type %q", env.Type)
}

func (h *Hub) toolCall(ctx context.Context, id string, c *conn, call protocol.ToolCall) {
	res, err := h.handler.ToolCall(ctx, id, call)
	if err != nil {
		res = &protocol.ToolResult{CallID: call.CallID, Error: err.Error()}
	}
	if res == nil {
		return // answered later, through ToolResult
	}
	if err := c.send(ctx, protocol.TypeToolResult, res); err != nil {
		h.log.Warn("tool result", "worker", id, "err", err)
	}
}

func decodeThen[T any](env protocol.Envelope, f func(T) error) error {
	var v T
	if err := json.Unmarshal(env.Payload, &v); err != nil {
		return err
	}
	return f(v)
}

// runs.Gateway

func (h *Hub) send(ctx context.Context, workerID, typ string, payload any) error {
	h.mu.Lock()
	c, ok := h.conns[workerID]
	h.mu.Unlock()
	if !ok {
		return fmt.Errorf("worker %s is not connected: %w", workerID, core.ErrNotFound)
	}
	return c.send(ctx, typ, payload)
}

func (h *Hub) StartRun(ctx context.Context, workerID string, spec protocol.RunSpec) error {
	return h.send(ctx, workerID, protocol.TypeStartRun, protocol.StartRun{Run: spec})
}

func (h *Hub) StopRun(ctx context.Context, workerID string, s protocol.StopRun) error {
	return h.send(ctx, workerID, protocol.TypeStopRun, s)
}

func (h *Hub) ToolResult(ctx context.Context, workerID string, r protocol.ToolResult) error {
	return h.send(ctx, workerID, protocol.TypeToolResult, r)
}

func (h *Hub) Deliver(ctx context.Context, workerID string, d protocol.DeliverMessage) error {
	return h.send(ctx, workerID, protocol.TypeDeliverMessage, d)
}

// fleet.Link

func (h *Hub) Configure(ctx context.Context, workerID string, s protocol.WorkerSettings) error {
	return h.send(ctx, workerID, protocol.TypeConfigure, protocol.Configure{Settings: s})
}

func (h *Hub) KeepToken(ctx context.Context, workerID string, t protocol.KeepToken) error {
	return h.send(ctx, workerID, protocol.TypeKeepToken, t)
}

func (h *Hub) DropToken(ctx context.Context, workerID string, t protocol.DropToken) error {
	return h.send(ctx, workerID, protocol.TypeDropToken, t)
}

func (h *Hub) CheckSignIns(ctx context.Context, workerID string, c protocol.CheckSignIns) error {
	return h.send(ctx, workerID, protocol.TypeCheckSignIns, c)
}

func (h *Hub) StartSignIn(ctx context.Context, workerID string, s protocol.StartSignIn) error {
	return h.send(ctx, workerID, protocol.TypeStartSignIn, s)
}

func (h *Hub) SignInInput(ctx context.Context, workerID string, in protocol.SignInInput) error {
	return h.send(ctx, workerID, protocol.TypeSignInInput, in)
}

func (h *Hub) StopSignIn(ctx context.Context, workerID string, s protocol.StopSignIn) error {
	return h.send(ctx, workerID, protocol.TypeStopSignIn, s)
}

// Disconnect drops a worker's connection, if it has one.
func (h *Hub) Disconnect(workerID string) {
	h.mu.Lock()
	c, ok := h.conns[workerID]
	h.mu.Unlock()
	if ok {
		c.ws.Close(websocket.StatusPolicyViolation, "removed in the web UI")
	}
}
