package mcps

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/bitbyone/uniflow/internal/server/core"
)

// signInTimeout is how long the person has to sign in.
const signInTimeout = 10 * time.Minute

type signingIn struct {
	SignIn
	server int64
	until  time.Time
}

// SignIn starts signing in to a server and returns the page to open; the
// browser comes back to redirect, whose answer SignedIn takes.
func (s *Service) SignIn(ctx context.Context, id int64, redirect string) (string, error) {
	srv, err := s.store.GetMCPServer(ctx, id)
	if err != nil {
		return "", err
	}
	if srv.Auth != OAuth {
		return "", fmt.Errorf("%s has no sign-in in the browser: %w", srv.Name, core.ErrInvalid)
	}
	in, err := s.client.SignIn(ctx, srv.URL, redirect)
	if err != nil {
		return "", fmt.Errorf("%w: %w", err, core.ErrInvalid)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for state, o := range s.signIns {
		if o.server == id || s.now().After(o.until) {
			o.Cancel()
			delete(s.signIns, state)
		}
	}
	s.signIns[in.State] = signingIn{SignIn: in, server: id, until: s.now().Add(signInTimeout)}
	return in.URL, nil
}

// SignedIn takes the answer the person's browser came back with, keeps
// the sign-in and looks at the server's tools. It returns the server.
func (s *Service) SignedIn(ctx context.Context, state, code, iss, refusal string) (Server, error) {
	s.mu.Lock()
	in, ok := s.signIns[state]
	delete(s.signIns, state)
	s.mu.Unlock()
	if !ok || s.now().After(in.until) {
		return Server{}, fmt.Errorf("this sign-in is over: start it again: %w", core.ErrInvalid)
	}
	defer in.Cancel()
	srv, err := s.store.GetMCPServer(ctx, in.server)
	if err != nil {
		return srv, err
	}
	if code == "" {
		return srv, fmt.Errorf("not signed in: %s: %w", refusal, core.ErrInvalid)
	}
	secret, err := in.Finish(ctx, code, iss)
	if err != nil {
		return srv, fmt.Errorf("%w: %w", err, core.ErrInvalid)
	}
	lock := s.renewing(srv.ID)
	lock.Lock()
	err = s.store.PutMCPSecret(ctx, srv.ID, secret)
	lock.Unlock()
	if err != nil {
		return srv, err
	}
	return srv, s.Check(ctx, srv.ID)
}

func (s *Service) renewing(id int64) *sync.Mutex {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.renewal[id] == nil {
		s.renewal[id] = &sync.Mutex{}
	}
	return s.renewal[id]
}

// secret is a server's, its sign-in renewed when it is about to run out.
// Only one renewal goes on at a time: a server may take each only once.
func (s *Service) secret(ctx context.Context, srv Server) (string, error) {
	if srv.Auth == None {
		return "", nil
	}
	if srv.Auth == Header {
		return s.store.MCPSecret(ctx, srv.ID)
	}
	lock := s.renewing(srv.ID)
	lock.Lock()
	defer lock.Unlock()
	had, err := s.store.MCPSecret(ctx, srv.ID)
	if err != nil {
		return "", err
	}
	if had == "" {
		return "", ErrSignIn
	}
	// Renewed for good even if the caller gives up: the old one may be
	// worth nothing by then.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), lookTimeout)
	defer cancel()
	secret, err := s.client.Renew(ctx, had)
	if err != nil || secret == had {
		return secret, err
	}
	if err := s.store.PutMCPSecret(ctx, srv.ID, secret); err != nil && !errors.Is(err, core.ErrNotFound) {
		return "", err
	}
	return secret, nil
}
