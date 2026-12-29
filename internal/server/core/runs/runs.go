// Package runs puts agents to work on threads: it queues a run, dispatches it
// to a worker, renders its prompt, serves its tool calls and gets the
// person's messages to it.
package runs

import (
	"context"
	"time"

	"github.com/bitbyone/uniflow/internal/protocol"
)

type State string

const (
	StateQueued   State = "queued"
	StateAssigned State = "assigned"
	StateRunning  State = "running"
	StateFinished State = "finished"
	StateFailed   State = "failed"
	StateStopped  State = "stopped"
)

// Active reports whether the run is still to do something.
func (s State) Active() bool { return s == StateQueued || s.OnWorker() }

// OnWorker reports whether the run holds a worker's slot.
func (s State) OnWorker() bool { return s == StateAssigned || s == StateRunning }

type Run struct {
	ID            int64  `json:"id"`
	ThreadID      int64  `json:"thread_id"`
	Persona       string `json:"persona"`
	State         State  `json:"state"`
	WorkerID      string `json:"worker_id"`
	Agent         string `json:"agent"`
	Model         string `json:"model"`
	Effort        string `json:"effort"`
	Env           string `json:"env"`
	Token         string `json:"-"`
	ReadCursor    int64  `json:"read_cursor"`
	Summary       string `json:"summary"`
	Error         string `json:"error"`
	AttachCommand string `json:"attach_command"`
	// Usage is what the run used so far, as its agent reports it.
	Usage protocol.Usage `json:"usage"`
	// GivenTokens is about how much uniflow gave it at its start: its
	// prompt and the tools of its MCP servers.
	GivenTokens int64 `json:"given_tokens"`
	// Steps are what its start came to, and when.
	Steps      []Step     `json:"steps"`
	CreatedAt  time.Time  `json:"created_at"`
	AssignedAt *time.Time `json:"assigned_at"`
	StartedAt  *time.Time `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at"`
}

type LogLine struct {
	ID    int64     `json:"id"`
	RunID int64     `json:"run_id"`
	Line  string    `json:"line"`
	At    time.Time `json:"at"`
}

type Store interface {
	CreateRun(ctx context.Context, r *Run) error
	GetRun(ctx context.Context, id int64) (Run, error)
	LockRun(ctx context.Context, id int64) (Run, error)
	UpdateRun(ctx context.Context, r Run) error
	ListRuns(ctx context.Context, threadID int64) ([]Run, error)
	// LockQueuedRuns locks up to limit queued runs, oldest first, skipping
	// those another transaction holds.
	LockQueuedRuns(ctx context.Context, limit int) ([]Run, error)
	// ActiveRuns lists runs that are queued or on a worker.
	ActiveRuns(ctx context.Context) ([]Run, error)
	// LastMeasured is the latest run of an agent with a model that said
	// how full its context was at its start.
	LastMeasured(ctx context.Context, agent, model string) (Run, error)
	AppendLogs(ctx context.Context, runID int64, lines []string) error
	SetRunUsage(ctx context.Context, runID int64, u protocol.Usage) error
	SetRunSteps(ctx context.Context, runID int64, steps []Step) error
	// StartedRuns are the latest runs in an env whose start told its steps,
	// the latest first.
	StartedRuns(ctx context.Context, env string, limit int) ([]Run, error)
	// EndedRuns are the runs that ended last, the latest first.
	EndedRuns(ctx context.Context, limit int) ([]Run, error)
	ListLogs(ctx context.Context, runID, afterID int64, limit int) ([]LogLine, error)
}

// Gateway reaches connected workers. Implemented by the hub adapter.
type Gateway interface {
	StartRun(ctx context.Context, workerID string, spec protocol.RunSpec) error
	StopRun(ctx context.Context, workerID string, s protocol.StopRun) error
	ToolResult(ctx context.Context, workerID string, r protocol.ToolResult) error
	Deliver(ctx context.Context, workerID string, d protocol.DeliverMessage) error
}

// Renderer turns diagram source into a PNG. Implemented by render.
type Renderer interface {
	RenderMermaid(ctx context.Context, src string) ([]byte, error)
}
