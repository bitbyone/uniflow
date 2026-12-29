package threads

import (
	"context"
	"time"

	"github.com/bitbyone/uniflow/internal/server/core"
)

// FlowRun is where a thread is in the flow it runs: the flow as it was when
// the thread started it, the step it is at, how often each step ran, and
// what each handed on (ADR 0019).
type FlowRun struct {
	ThreadID int64  `json:"thread_id"`
	Name     string `json:"name"`
	Source   string `json:"source"`
	// Step is the step at work, "" once the flow ended, which Ended says
	// how: done or fail.
	Step    string                `json:"step"`
	Ended   string                `json:"ended,omitempty"`
	Visits  map[string]int        `json:"visits"`
	Outputs map[string]StepOutput `json:"outputs"`
	// Extra rounds the person allowed a step past its max_visits.
	Extra     map[string]int `json:"extra,omitempty"`
	UpdatedAt time.Time      `json:"updated_at"`
}

// StepOutput is what a step handed on when it last ran.
type StepOutput struct {
	Summary string `json:"summary"`
	Outcome string `json:"outcome"`
	Round   int    `json:"round"`
	By      string `json:"by"`
}

// Active reports whether the flow still has a step at work.
func (f FlowRun) Active() bool { return f.Step != "" }

func (s *Service) FlowRun(ctx context.Context, threadID int64) (FlowRun, bool, error) {
	return s.store.GetFlowRun(ctx, threadID)
}

// SaveFlowRun keeps where a thread's flow is, in the transaction under way.
func (s *Service) SaveFlowRun(ctx context.Context, f FlowRun) error {
	f.UpdatedAt = s.now()
	return s.commit(ctx, func(ctx context.Context) error {
		if err := s.store.PutFlowRun(ctx, f); err != nil {
			return err
		}
		publish(ctx, core.LiveThreadUpdated, f.ThreadID, f.ThreadID)
		return nil
	})
}

// SetFlow names the flow the thread runs; "free" when its lead decides.
func (s *Service) SetFlow(ctx context.Context, threadID int64, flow string) error {
	return s.withThread(ctx, threadID, func(ctx context.Context, t *Thread) error {
		t.Flow = flow
		return nil
	})
}
