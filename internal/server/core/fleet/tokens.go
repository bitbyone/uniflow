package fleet

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core"
)

// Token is a token the control plane hands out to the workers, which
// keep it in their machines' keychains: a service's, for one env's
// sandboxes or, with no Env, every env's. Its value is never shown again;
// Version tells one value from the next.
type Token struct {
	protocol.Token `yaml:",inline"`
	Value          string    `json:"-" yaml:"value"`
	Version        string    `json:"version" yaml:"version"`
	UpdatedAt      time.Time `json:"updated_at" yaml:"updated_at"`
}

// TokenView is a token as the web UI shows it: with each worker it is for
// and how far that worker got, never with its value.
type TokenView struct {
	Token
	Workers []TokenAt `json:"workers"`
}

// TokenAt is how far a worker got with a token.
type TokenAt struct {
	WorkerID string `json:"worker_id"`
	State    string `json:"state"`
	Error    string `json:"error,omitempty"`
}

// How far a worker got with a token.
const (
	TokenKept    = "kept"
	TokenSending = "sending" // sent, not answered yet
	TokenFailed  = "failed"
	TokenOffline = "offline" // sent when the worker connects
)

// TokenStore keeps the tokens; the files store encrypts their values.
type TokenStore interface {
	ListTokens(ctx context.Context) ([]Token, error)
	PutToken(ctx context.Context, t Token) error
	DeleteToken(ctx context.Context, t protocol.Token) error
}

// sent is what the control plane sent a worker of a token, until the
// worker's machine shows it kept, or the answer that it failed: such a
// token is not sent again until it changes or the worker connects again.
type sent struct {
	version string
	drop    bool
	err     string
}

var serviceRE = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

// Tokens lists the tokens, with how far each worker it is for got.
func (s *Service) Tokens(ctx context.Context) ([]TokenView, error) {
	ts, err := s.tokens.ListTokens(ctx)
	if err != nil {
		return nil, err
	}
	ws, err := s.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]TokenView, 0, len(ts))
	for _, t := range ts {
		v := TokenView{Token: t, Workers: []TokenAt{}}
		for _, w := range ws {
			if w.Approved && w.wants(t.Token) {
				v.Workers = append(v.Workers, s.tokenAt(w, t))
			}
		}
		out = append(out, v)
	}
	return out, nil
}

func (s *Service) tokenAt(w Worker, t Token) TokenAt {
	at := TokenAt{WorkerID: w.ID, State: TokenOffline}
	s.mu.Lock()
	sn, ok := s.sent[w.ID][t.Key()]
	s.mu.Unlock()
	switch {
	case w.Status.Machine.Tokens[t.Key()] == t.Version:
		at.State = TokenKept
	case !w.Status.Online:
	case ok && sn.err != "" && sn.version == t.Version:
		at.State, at.Error = TokenFailed, sn.err
	default:
		at.State = TokenSending
	}
	return at
}

// wants reports whether a worker's machine takes a token: one of every
// env's where it has unibox and an env, an env's where it has that env.
func (w Worker) wants(t protocol.Token) bool {
	m := w.Status.Machine
	if m.Unibox == "" {
		return false
	}
	if t.Env == "" {
		return len(m.Envs) > 0
	}
	return slices.ContainsFunc(m.Envs, func(e protocol.Env) bool { return e.Name == t.Env })
}

// SetToken keeps a token's new value and hands it to every worker that
// takes it.
func (s *Service) SetToken(ctx context.Context, t protocol.Token, value string) error {
	value = strings.TrimSpace(value)
	switch {
	case !serviceRE.MatchString(t.Service):
		return fmt.Errorf("service %q: lower case letters, digits and dashes, as sbx names them: %w", t.Service, core.ErrInvalid)
	case t.Env != "" && !idRE.MatchString(t.Env):
		return fmt.Errorf("env %q: %w", t.Env, core.ErrInvalid)
	case value == "":
		return fmt.Errorf("the token is empty: %w", core.ErrInvalid)
	case strings.ContainsAny(value, "\r\n"):
		return fmt.Errorf("a token is one line: %w", core.ErrInvalid)
	}
	tok := Token{Token: t, Value: value, Version: newVersion(), UpdatedAt: s.now()}
	if err := s.commitTokens(ctx, func(ctx context.Context) error { return s.tokens.PutToken(ctx, tok) }); err != nil {
		return err
	}
	return s.SyncTokens(ctx)
}

// RemoveToken forgets a token and has the workers that keep it forget it.
func (s *Service) RemoveToken(ctx context.Context, t protocol.Token) error {
	if err := s.commitTokens(ctx, func(ctx context.Context) error { return s.tokens.DeleteToken(ctx, t) }); err != nil {
		return err
	}
	return s.SyncTokens(ctx)
}

// SyncTokens hands each online worker the tokens it takes and lacks, and
// has it forget those it keeps that are gone.
func (s *Service) SyncTokens(ctx context.Context) error {
	ws, err := s.Available(ctx)
	if err != nil {
		return err
	}
	var errs []error
	for _, w := range ws {
		errs = append(errs, s.syncTokens(ctx, w))
	}
	return errors.Join(errs...)
}

func (s *Service) syncTokens(ctx context.Context, w Worker) error {
	ts, err := s.tokens.ListTokens(ctx)
	if err != nil {
		return err
	}
	have := w.Status.Machine.Tokens
	want := map[string]bool{}
	var errs []error
	for _, t := range ts {
		if !w.wants(t.Token) {
			continue
		}
		want[t.Key()] = true
		if have[t.Key()] == t.Version {
			s.settled(w.ID, t.Key())
			continue
		}
		if !s.send(w.ID, t.Key(), sent{version: t.Version}) {
			continue
		}
		errs = append(errs, s.link.KeepToken(ctx, w.ID, protocol.KeepToken{Token: t.Token, Version: t.Version, Value: t.Value}))
	}
	s.mu.Lock()
	for key, sn := range s.sent[w.ID] {
		if _, kept := have[key]; sn.drop && !kept {
			delete(s.sent[w.ID], key)
		}
	}
	s.mu.Unlock()
	for key := range have {
		if want[key] || !s.send(w.ID, key, sent{drop: true}) {
			continue
		}
		errs = append(errs, s.link.DropToken(ctx, w.ID, protocol.DropToken{Token: tokenOf(key)}))
	}
	return errors.Join(errs...)
}

// send records that a token goes to a worker, unless it went already.
func (s *Service) send(workerID, key string, sn sent) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if was, ok := s.sent[workerID][key]; ok && was.version == sn.version && was.drop == sn.drop {
		return false
	}
	if s.sent[workerID] == nil {
		s.sent[workerID] = map[string]sent{}
	}
	s.sent[workerID][key] = sn
	return true
}

// settled forgets what was sent of a token the worker's machine shows as
// the control plane has it.
func (s *Service) settled(workerID, key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sent[workerID], key)
}

// TokenKept takes a worker's answer about a token: one that failed is not
// sent again until it changes; one kept waits for the worker's machine to
// show it.
func (s *Service) TokenKept(_ context.Context, workerID string, k protocol.TokenKept) error {
	s.mu.Lock()
	if sn, ok := s.sent[workerID][k.Key()]; ok && k.Error != "" {
		sn.err = k.Error
		s.sent[workerID][k.Key()] = sn
	}
	s.mu.Unlock()
	s.pub.Publish(core.LiveEvent{Kind: core.LiveWorkerUpdated, WorkerID: workerID})
	return nil
}

func (s *Service) commitTokens(ctx context.Context, fn func(ctx context.Context) error) error {
	return core.Commit(ctx, s.tx, s.pub, func(ctx context.Context) error {
		core.OutboxFrom(ctx).Publish(core.LiveEvent{Kind: core.LiveConfigUpdated})
		return fn(ctx)
	})
}

// tokenOf is the token a key names.
func tokenOf(key string) protocol.Token {
	service, env, _ := strings.Cut(key, "@")
	if env == "*" {
		env = ""
	}
	return protocol.Token{Service: service, Env: env}
}

func newVersion() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
