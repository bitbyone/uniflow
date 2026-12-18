// Package fleet is the registry of worker machines: what each offers and
// how it is doing.
package fleet

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core"
)

type Worker struct {
	ID       string           `json:"id"`
	Hostname string           `json:"hostname"`
	Version  string           `json:"version"`
	Runner   string           `json:"runner"`
	Envs     []string         `json:"envs"`
	Agents   []string         `json:"agents"`
	Slots    int              `json:"slots"`
	SSHHost  string           `json:"ssh_host"`
	Metrics  protocol.Metrics `json:"metrics"`
	Running  []int64          `json:"running"`
	Online   bool             `json:"online"`
	LastSeen time.Time        `json:"last_seen"`
}

// Offers reports whether the worker can run an agent in an env. A worker
// that lists no envs or agents takes any.
func (w Worker) Offers(env, agent string) bool {
	ok := func(list []string, v string) bool { return len(list) == 0 || slices.Contains(list, v) }
	return ok(w.Envs, env) && ok(w.Agents, agent)
}

type Store interface {
	UpsertWorker(ctx context.Context, w Worker) error
	GetWorker(ctx context.Context, id string) (Worker, error)
	ListWorkers(ctx context.Context) ([]Worker, error)
}

type Service struct {
	store Store
	tx    core.TxRunner
	pub   core.Publisher
	now   func() time.Time
}

func NewService(store Store, tx core.TxRunner, pub core.Publisher) *Service {
	return &Service{store: store, tx: tx, pub: pub, now: time.Now}
}

func (s *Service) List(ctx context.Context) ([]Worker, error) { return s.store.ListWorkers(ctx) }

func (s *Service) Get(ctx context.Context, id string) (Worker, error) {
	return s.store.GetWorker(ctx, id)
}

// Online lists the connected workers.
func (s *Service) Online(ctx context.Context) ([]Worker, error) {
	all, err := s.store.ListWorkers(ctx)
	return slices.DeleteFunc(all, func(w Worker) bool { return !w.Online }), err
}

// Connected registers a worker that said hello.
func (s *Service) Connected(ctx context.Context, h protocol.Hello) error {
	return s.update(ctx, h.WorkerID, func(w *Worker) {
		w.Hostname, w.Version, w.Runner = h.Hostname, h.Version, h.Runner
		w.Envs, w.Agents, w.Slots, w.SSHHost = h.Envs, h.Agents, h.Slots, h.SSHHost
		w.Running = h.RunningRuns
		w.Online = true
	})
}

func (s *Service) Heartbeat(ctx context.Context, id string, hb protocol.Heartbeat) error {
	return s.update(ctx, id, func(w *Worker) {
		w.Metrics, w.Running, w.Online = hb.Metrics, hb.RunningRuns, true
	})
}

func (s *Service) Disconnected(ctx context.Context, id string) error {
	return s.update(ctx, id, func(w *Worker) { w.Online = false })
}

func (s *Service) update(ctx context.Context, id string, f func(*Worker)) error {
	return core.Commit(ctx, s.tx, s.pub, func(ctx context.Context) error {
		w, err := s.store.GetWorker(ctx, id)
		if errors.Is(err, core.ErrNotFound) {
			w, err = Worker{ID: id}, nil
		}
		if err != nil {
			return err
		}
		f(&w)
		w.LastSeen = s.now()
		core.OutboxFrom(ctx).Publish(core.LiveEvent{Kind: core.LiveWorkerUpdated, WorkerID: id})
		return s.store.UpsertWorker(ctx, w)
	})
}
