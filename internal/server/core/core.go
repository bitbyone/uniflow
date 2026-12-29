// Package core is the shared kernel of uniflow's domain slices: errors,
// transactions and live events. The slices live in its subpackages.
package core

import (
	"context"
	"errors"
)

var (
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("conflict")
	ErrInvalid  = errors.New("invalid")
)

// TxRunner runs fn in one transaction. The transaction travels in the
// context fn gets, so stores of every slice join it.
type TxRunner interface {
	InTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// LiveEvent tells the web UI and the Slack adapter what changed, after it
// is committed.
type LiveEvent struct {
	Kind     string `json:"kind"`
	ThreadID int64  `json:"thread_id,omitempty"`
	WorkerID string `json:"worker_id,omitempty"`
	ID       int64  `json:"id,omitempty"`
}

// Live event kinds. Each names what to refetch.
const (
	LiveThreadUpdated   = "thread.updated"
	LiveMessageCreated  = "message.created"
	LiveMessageUpdated  = "message.updated"
	LiveQuestionUpdated = "question.updated"
	LiveRunUpdated      = "run.updated"
	LiveRunLog          = "run.log"
	LiveThreadEvent     = "thread.event"
	LivePlanUpdated     = "plan.updated"
	LiveWorkerUpdated   = "worker.updated"
	LiveConfigUpdated   = "config.updated"

	LiveKnowledgeUpdated = "knowledge.updated"
	LiveMCPUpdated       = "mcp.updated"
)

// Publisher fans live events out.
type Publisher interface {
	Publish(e LiveEvent)
}

// Outbox collects what is to happen once a transaction commits: live
// events, and side effects such as messages to workers.
type Outbox struct {
	events []LiveEvent
	after  []func()
}

func (o *Outbox) Publish(e LiveEvent) { o.events = append(o.events, e) }

// After queues f to run after the commit.
func (o *Outbox) After(f func()) { o.after = append(o.after, f) }

type outboxKey struct{}

// OutboxFrom returns the outbox of the transaction in ctx. Outside of
// Commit it returns a throwaway one.
func OutboxFrom(ctx context.Context) *Outbox {
	if o, ok := ctx.Value(outboxKey{}).(*Outbox); ok {
		return o
	}
	return &Outbox{}
}

// Commit runs fn in a transaction, then publishes the outbox's events and
// runs its side effects, unless fn failed. Nested calls join the outer one.
func Commit(ctx context.Context, tx TxRunner, pub Publisher, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(outboxKey{}).(*Outbox); ok {
		return fn(ctx)
	}
	out := &Outbox{}
	ctx = context.WithValue(ctx, outboxKey{}, out)
	if err := tx.InTx(ctx, fn); err != nil {
		return err
	}
	for _, e := range out.events {
		pub.Publish(e)
	}
	for _, f := range out.after {
		f()
	}
	return nil
}
