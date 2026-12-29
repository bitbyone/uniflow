package runs

import (
	"context"
	"slices"
	"time"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core"
)

// Step is a protocol.Step a run's start came to.
type Step struct {
	Name string    `json:"name"`
	At   time.Time `json:"at"`
}

// RunStep keeps how far a run's start is.
func (s *Service) RunStep(ctx context.Context, workerID string, st protocol.RunStep) error {
	return s.commit(ctx, func(ctx context.Context) error {
		r, err := s.onWorker(ctx, workerID, st.RunID)
		if err != nil {
			return err
		}
		return s.step(ctx, r, st.Step)
	})
}

// step takes a run's start to a step. Reports may come in another order
// than they were sent: a start never goes back.
func (s *Service) step(ctx context.Context, r Run, name string) error {
	at := func(name string) int { return slices.Index(protocol.Steps, name) }
	if at(name) < 0 || len(r.Steps) > 0 && at(name) <= at(r.Steps[len(r.Steps)-1].Name) {
		return nil
	}
	if err := s.Store.SetRunSteps(ctx, r.ID, append(slices.Clone(r.Steps), Step{Name: name, At: s.now()})); err != nil {
		return err
	}
	core.OutboxFrom(ctx).Publish(core.LiveEvent{Kind: core.LiveRunUpdated, ThreadID: r.ThreadID, ID: r.ID})
	return nil
}

const (
	// usualOf is how many earlier starts say how long a step usually takes,
	// and usualFrom how many it takes to say it.
	usualOf   = 30
	usualFrom = 5
	// usualLeast is what no one minds waiting.
	usualLeast = 10 * time.Second
)

// usual is how long each step of a start in an env takes at most, but for a
// rare one: half as long again as nine in ten of the earlier ones.
func (s *Service) usual(ctx context.Context, env string) (map[string]time.Duration, error) {
	rs, err := s.Store.StartedRuns(ctx, env, usualOf)
	if err != nil {
		return nil, err
	}
	took := map[string][]time.Duration{}
	for _, r := range rs {
		for i := 1; i < len(r.Steps); i++ {
			was := r.Steps[i-1]
			took[was.Name] = append(took[was.Name], r.Steps[i].At.Sub(was.At))
		}
	}
	out := map[string]time.Duration{}
	for name, ds := range took {
		if len(ds) < usualFrom {
			continue
		}
		slices.Sort(ds)
		out[name] = max(usualLeast, ds[(len(ds)*9-1)/10]*3/2)
	}
	return out, nil
}
