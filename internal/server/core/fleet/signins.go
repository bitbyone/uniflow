package fleet

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core"
)

// SignIn is an agent's sign-in running on a worker for the person in the
// web UI: what it printed, and how it ended. It is kept in memory while
// the control plane runs; nothing the person types in is kept.
type SignIn struct {
	ID        string    `json:"id"`
	WorkerID  string    `json:"worker_id"`
	Env       string    `json:"env"`
	Agent     string    `json:"agent"`
	Output    string    `json:"output"`
	Done      bool      `json:"done"`
	SignedIn  bool      `json:"signed_in"`
	Error     string    `json:"error,omitempty"`
	StartedAt time.Time `json:"started_at"`
}

// maxOutput is how much of a sign-in's output is kept, its end.
const maxOutput = 64 << 10

// signInsKept is how long a sign-in that ended is still shown.
const signInsKept = time.Hour

// CheckSignIns has a worker look at whether an env's agents are signed
// in, which starts the env's sandbox.
func (s *Service) CheckSignIns(ctx context.Context, workerID, env string) error {
	if _, err := s.ready(ctx, workerID, env); err != nil {
		return err
	}
	return s.link.CheckSignIns(ctx, workerID, protocol.CheckSignIns{Env: env})
}

// StartSignIn runs an agent's sign-in in an env's sandbox on a worker.
func (s *Service) StartSignIn(ctx context.Context, workerID, env, agent string) (SignIn, error) {
	e, err := s.ready(ctx, workerID, env)
	if err != nil {
		return SignIn{}, err
	}
	if !slices.Contains(e.Agents, agent) {
		return SignIn{}, fmt.Errorf("env %s on %s has no agent %s: %w", env, workerID, agent, core.ErrInvalid)
	}
	in := &SignIn{ID: newVersion(), WorkerID: workerID, Env: env, Agent: agent, StartedAt: s.now()}
	s.mu.Lock()
	for id, old := range s.signIns {
		if old.Done && s.now().Sub(old.StartedAt) > signInsKept {
			delete(s.signIns, id)
		}
	}
	s.signIns[in.ID] = in
	s.mu.Unlock()
	if err := s.link.StartSignIn(ctx, workerID, protocol.StartSignIn{ID: in.ID, Env: env, Agent: agent}); err != nil {
		s.ended(in.ID, false, err.Error())
		return SignIn{}, err
	}
	return *in, nil
}

// ready is an env of an approved, online worker's machine.
func (s *Service) ready(ctx context.Context, workerID, env string) (protocol.Env, error) {
	w, err := s.Get(ctx, workerID)
	switch {
	case err != nil:
		return protocol.Env{}, err
	case !w.Approved || !w.Status.Online:
		return protocol.Env{}, fmt.Errorf("worker %s is not approved and online: %w", workerID, core.ErrConflict)
	}
	i := slices.IndexFunc(w.Status.Machine.Envs, func(e protocol.Env) bool { return e.Name == env })
	if i < 0 {
		return protocol.Env{}, fmt.Errorf("worker %s has no env %s: %w", workerID, env, core.ErrNotFound)
	}
	e := w.Status.Machine.Envs[i]
	if e.Sandbox == "" {
		return e, fmt.Errorf("env %s on %s has no sandbox yet; create it on the machine with unibox sandbox create -e %s: %w", env, workerID, env, core.ErrConflict)
	}
	return e, nil
}

// GetSignIn is a sign-in as it is now.
func (s *Service) GetSignIn(_ context.Context, id string) (SignIn, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	in, ok := s.signIns[id]
	if !ok {
		return SignIn{}, fmt.Errorf("sign-in %s: %w", id, core.ErrNotFound)
	}
	return *in, nil
}

// TypeIntoSignIn types a line into a sign-in, such as the code the
// provider's page gave the person.
func (s *Service) TypeIntoSignIn(ctx context.Context, id, text string) error {
	in, err := s.GetSignIn(ctx, id)
	if err != nil {
		return err
	}
	if in.Done {
		return fmt.Errorf("the sign-in has ended: %w", core.ErrConflict)
	}
	return s.link.SignInInput(ctx, in.WorkerID, protocol.SignInInput{ID: id, Text: text})
}

// StopSignIn ends a sign-in.
func (s *Service) StopSignIn(ctx context.Context, id string) error {
	in, err := s.GetSignIn(ctx, id)
	if err != nil || in.Done {
		return err
	}
	return s.link.StopSignIn(ctx, in.WorkerID, protocol.StopSignIn{ID: id})
}

// SignInOutput takes what a sign-in printed.
func (s *Service) SignInOutput(_ context.Context, workerID string, o protocol.SignInOutput) error {
	s.mu.Lock()
	in, ok := s.signIns[o.ID]
	if ok && in.WorkerID == workerID {
		in.Output = tail(in.Output+plain(o.Text), maxOutput)
	}
	s.mu.Unlock()
	if !ok {
		return fmt.Errorf("output of sign-in %s, which is not going on", o.ID)
	}
	return nil
}

// SignInEnded takes how a sign-in ended.
func (s *Service) SignInEnded(_ context.Context, workerID string, e protocol.SignInEnded) error {
	s.mu.Lock()
	in, ok := s.signIns[e.ID]
	s.mu.Unlock()
	if !ok || in.WorkerID != workerID {
		return fmt.Errorf("end of sign-in %s, which is not going on", e.ID)
	}
	s.ended(e.ID, e.SignedIn, e.Error)
	return nil
}

func (s *Service) ended(id string, signedIn bool, why string) {
	s.mu.Lock()
	in, ok := s.signIns[id]
	if ok && !in.Done {
		in.Done, in.SignedIn, in.Error = true, signedIn, why
	}
	s.mu.Unlock()
	if ok {
		s.pub.Publish(core.LiveEvent{Kind: core.LiveWorkerUpdated, WorkerID: in.WorkerID})
	}
}

// endSignIns ends the sign-ins of a worker that went.
func (s *Service) endSignIns(workerID, why string) {
	s.mu.Lock()
	ids := []string{}
	for id, in := range s.signIns {
		if in.WorkerID == workerID && !in.Done {
			ids = append(ids, id)
		}
	}
	s.mu.Unlock()
	for _, id := range ids {
		s.ended(id, false, why)
	}
}

// ansi matches a terminal's escape sequences: colours, cursor moves,
// titles.
var ansi = regexp.MustCompile(`\x1b(\[[0-9;?]*[ -/]*[@-~]|\][^\x07\x1b]*(\x07|\x1b\\)|[@-Z\\-_])`)

// plain is a terminal's output as text: no escape sequences, no carriage
// returns before a line's end.
func plain(s string) string {
	s = ansi.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "\n")
}

func tail(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[len(s)-n:]
}
