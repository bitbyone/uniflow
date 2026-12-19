// Package fleet is the registry of worker machines: their registration
// and approval, the settings the person gives each, and how each is doing.
package fleet

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sync"
	"time"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core"
)

// Worker is a registered machine. Its Status is live and not stored.
type Worker struct {
	ID           string                  `json:"id" yaml:"id"`
	Hostname     string                  `json:"hostname" yaml:"hostname"`
	Approved     bool                    `json:"approved" yaml:"approved"`
	SecretHash   string                  `json:"-" yaml:"secret_hash"`
	Settings     protocol.WorkerSettings `json:"settings" yaml:"settings"`
	RegisteredAt time.Time               `json:"registered_at" yaml:"registered_at"`
	Status       Status                  `json:"status" yaml:"-"`
	// Gaps are what its machine lacks for runs, worked out live.
	Gaps []Gap `json:"gaps" yaml:"-"`
}

type Status struct {
	Online   bool             `json:"online"`
	Version  string           `json:"version"`
	Metrics  protocol.Metrics `json:"metrics"`
	Machine  protocol.Machine `json:"machine"`
	Running  []int64          `json:"running"`
	LastSeen time.Time        `json:"last_seen"`
}

// Offers reports whether the worker can run an agent in an env: its
// machine has the env with uniflow's kit, and the agent. The demo runner
// needs neither.
func (w Worker) Offers(env, agent string) bool {
	return w.Settings.Runner == protocol.RunnerDemo || w.Status.Machine.Ready(env, agent)
}

// DefaultSettings are what an approved worker starts with.
func DefaultSettings() protocol.WorkerSettings {
	return protocol.WorkerSettings{
		Runner: protocol.RunnerUnibox, Slots: 2,
		MCPListen: "127.0.0.1:7071", MCPPublicURL: "http://host.docker.internal:7071/mcp",
		HeartbeatSeconds: 10, DemoStepMillis: 2000,
	}
}

type Store interface {
	UpsertWorker(ctx context.Context, w Worker) error
	GetWorker(ctx context.Context, id string) (Worker, error)
	ListWorkers(ctx context.Context) ([]Worker, error)
	DeleteWorker(ctx context.Context, id string) error
}

// Link reaches connected workers. Implemented by the hub adapter.
type Link interface {
	Configure(ctx context.Context, workerID string, s protocol.WorkerSettings) error
	Disconnect(workerID string)
	KeepToken(ctx context.Context, workerID string, t protocol.KeepToken) error
	DropToken(ctx context.Context, workerID string, t protocol.DropToken) error
	CheckSignIns(ctx context.Context, workerID string, c protocol.CheckSignIns) error
	StartSignIn(ctx context.Context, workerID string, s protocol.StartSignIn) error
	SignInInput(ctx context.Context, workerID string, in protocol.SignInInput) error
	StopSignIn(ctx context.Context, workerID string, s protocol.StopSignIn) error
}

type Service struct {
	store  Store
	tokens TokenStore
	tx     core.TxRunner
	pub    core.Publisher
	link   Link
	now    func() time.Time

	mu      sync.Mutex
	status  map[string]Status
	sent    map[string]map[string]sent // by worker and token key
	signIns map[string]*SignIn
}

func NewService(store Store, tokens TokenStore, tx core.TxRunner, pub core.Publisher, link Link) *Service {
	return &Service{store: store, tokens: tokens, tx: tx, pub: pub, link: link, now: time.Now,
		status: map[string]Status{}, sent: map[string]map[string]sent{}, signIns: map[string]*SignIn{}}
}

var idRE = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

// Register records a worker that announced itself; it waits for approval.
// Registering again with the same secret changes nothing; with another,
// only while it is not approved yet.
func (s *Service) Register(ctx context.Context, r protocol.Register) error {
	if !idRE.MatchString(r.WorkerID) {
		return fmt.Errorf("worker id %q: lower case letters, digits and dashes: %w", r.WorkerID, core.ErrInvalid)
	}
	if len(r.Secret) < 32 {
		return fmt.Errorf("worker secret too short: %w", core.ErrInvalid)
	}
	return s.commit(ctx, r.WorkerID, func(ctx context.Context) error {
		w, err := s.store.GetWorker(ctx, r.WorkerID)
		switch {
		case errors.Is(err, core.ErrNotFound):
			w = Worker{ID: r.WorkerID, RegisteredAt: s.now()}
		case err != nil:
			return err
		case w.Approved && w.SecretHash != hash(r.Secret):
			return fmt.Errorf("worker %s is registered already; remove it in the web UI to register it again: %w", w.ID, core.ErrConflict)
		}
		w.Hostname, w.SecretHash = r.Hostname, hash(r.Secret)
		return s.store.UpsertWorker(ctx, w)
	})
}

// Authenticate checks a worker's credential.
func (s *Service) Authenticate(ctx context.Context, id, secret string) (Worker, error) {
	w, err := s.store.GetWorker(ctx, id)
	if err != nil {
		return w, err
	}
	if subtle.ConstantTimeCompare([]byte(w.SecretHash), []byte(hash(secret))) != 1 {
		return w, fmt.Errorf("worker %s: wrong secret: %w", id, core.ErrInvalid)
	}
	return w, nil
}

// Approve lets a worker run agents, with default settings unless it has
// some, and sends them to it.
func (s *Service) Approve(ctx context.Context, id string) error {
	return s.change(ctx, id, func(w *Worker) error {
		w.Approved = true
		if w.Settings.Runner == "" {
			w.Settings = DefaultSettings()
		}
		return nil
	})
}

// Configure replaces a worker's settings and sends them to it.
func (s *Service) Configure(ctx context.Context, id string, set protocol.WorkerSettings) error {
	if err := validate(set); err != nil {
		return err
	}
	return s.change(ctx, id, func(w *Worker) error {
		w.Settings = set
		return nil
	})
}

// Remove forgets a worker and drops its connection.
func (s *Service) Remove(ctx context.Context, id string) error {
	err := s.commit(ctx, id, func(ctx context.Context) error { return s.store.DeleteWorker(ctx, id) })
	if err == nil {
		s.link.Disconnect(id)
		s.mu.Lock()
		delete(s.status, id)
		delete(s.sent, id)
		s.mu.Unlock()
	}
	return err
}

func (s *Service) change(ctx context.Context, id string, f func(*Worker) error) error {
	var w Worker
	err := s.commit(ctx, id, func(ctx context.Context) error {
		var err error
		if w, err = s.store.GetWorker(ctx, id); err != nil {
			return err
		}
		if err := f(&w); err != nil {
			return err
		}
		return s.store.UpsertWorker(ctx, w)
	})
	if err != nil || !w.Approved || !s.statusOf(id).Online {
		return err
	}
	if err := s.link.Configure(ctx, id, w.Settings); err != nil {
		return err
	}
	w.Status = s.statusOf(id)
	return s.syncTokens(ctx, w)
}

// Live status, kept in memory.

// Connected marks a worker online and sends an approved one its settings.
func (s *Service) Connected(ctx context.Context, h protocol.Hello) error {
	w, err := s.store.GetWorker(ctx, h.WorkerID)
	if err != nil {
		return err
	}
	// What was sent before it connected again is sent again.
	s.mu.Lock()
	delete(s.sent, h.WorkerID)
	s.mu.Unlock()
	s.setStatus(h.WorkerID, func(st *Status) {
		st.Online, st.Version, st.Machine, st.Running = true, h.Version, h.Machine, h.RunningRuns
	})
	if !w.Approved {
		return nil
	}
	if err := s.link.Configure(ctx, w.ID, w.Settings); err != nil {
		return err
	}
	w.Status = s.statusOf(w.ID)
	return s.syncTokens(ctx, w)
}

func (s *Service) Heartbeat(ctx context.Context, id string, hb protocol.Heartbeat) error {
	s.setStatus(id, func(st *Status) {
		st.Online, st.Machine, st.Running = true, hb.Machine, hb.RunningRuns
		if hb.Metrics != (protocol.Metrics{}) {
			st.Metrics = hb.Metrics
		}
	})
	w, err := s.Get(ctx, id)
	if err != nil || !w.Approved {
		return err
	}
	return s.syncTokens(ctx, w)
}

func (s *Service) Disconnected(_ context.Context, id string) error {
	s.setStatus(id, func(st *Status) { st.Online = false })
	s.endSignIns(id, "the worker disconnected")
	return nil
}

func (s *Service) setStatus(id string, f func(*Status)) {
	s.mu.Lock()
	st := s.status[id]
	f(&st)
	st.LastSeen = s.now()
	s.status[id] = st
	s.mu.Unlock()
	s.pub.Publish(core.LiveEvent{Kind: core.LiveWorkerUpdated, WorkerID: id})
}

func (s *Service) statusOf(id string) Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status[id]
}

// Reads.

func (s *Service) List(ctx context.Context) ([]Worker, error) {
	ws, err := s.store.ListWorkers(ctx)
	for i := range ws {
		ws[i].Status = s.statusOf(ws[i].ID)
	}
	return ws, err
}

// Survey lists the workers with what each lacks for runs.
func (s *Service) Survey(ctx context.Context) ([]Worker, error) {
	ws, err := s.List(ctx)
	if err != nil {
		return nil, err
	}
	ts, err := s.tokens.ListTokens(ctx)
	if err != nil {
		return nil, err
	}
	for i := range ws {
		ws[i].Gaps = s.gaps(ws[i], ts)
	}
	return ws, nil
}

func (s *Service) Get(ctx context.Context, id string) (Worker, error) {
	w, err := s.store.GetWorker(ctx, id)
	w.Status = s.statusOf(id)
	return w, err
}

// Available lists the workers that may take runs: approved and online.
func (s *Service) Available(ctx context.Context) ([]Worker, error) {
	ws, err := s.List(ctx)
	return slices.DeleteFunc(ws, func(w Worker) bool { return !w.Approved || !w.Status.Online }), err
}

func (s *Service) commit(ctx context.Context, id string, fn func(ctx context.Context) error) error {
	return core.Commit(ctx, s.tx, s.pub, func(ctx context.Context) error {
		core.OutboxFrom(ctx).Publish(core.LiveEvent{Kind: core.LiveWorkerUpdated, WorkerID: id})
		return fn(ctx)
	})
}

func validate(set protocol.WorkerSettings) error {
	switch {
	case set.Runner != protocol.RunnerUnibox && set.Runner != protocol.RunnerDemo:
		return fmt.Errorf("runner %q: unibox or demo: %w", set.Runner, core.ErrInvalid)
	case set.Slots < 1:
		return fmt.Errorf("a worker needs at least one slot: %w", core.ErrInvalid)
	case set.MCPListen == "":
		return fmt.Errorf("the MCP listen address is needed: %w", core.ErrInvalid)
	case set.HeartbeatSeconds < 1:
		return fmt.Errorf("heartbeat: at least a second: %w", core.ErrInvalid)
	}
	return nil
}

func hash(secret string) string {
	h := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(h[:])
}
