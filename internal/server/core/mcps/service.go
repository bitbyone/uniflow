package mcps

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/bitbyone/uniflow/internal/server/core"
)

const (
	// checkEvery is how often the servers' tools are looked at.
	checkEvery = 30 * time.Minute
	// lookTimeout bounds one look.
	lookTimeout = 30 * time.Second
	// callTimeout bounds one tool call.
	callTimeout = 10 * time.Minute
)

// serverName is part of an address and of the tools' names agents see.
var serverName = regexp.MustCompile(`^[a-z0-9]([a-z0-9_-]{0,38}[a-z0-9])?$`)

// headerName is an HTTP header's.
var headerName = regexp.MustCompile("^[A-Za-z0-9!#$%&'*+.^_`|~-]{1,100}$")

type Service struct {
	store  Store
	tx     core.TxRunner
	pub    core.Publisher
	client Client
	log    *slog.Logger
	now    func() time.Time

	mu      sync.Mutex
	renewal map[int64]*sync.Mutex // one renewal of a server's sign-in at a time
	signIns map[string]signingIn  // by state
}

func NewService(store Store, tx core.TxRunner, pub core.Publisher, client Client, log *slog.Logger) *Service {
	if log == nil {
		log = slog.Default()
	}
	return &Service{store: store, tx: tx, pub: pub, client: client, log: log, now: time.Now,
		renewal: map[int64]*sync.Mutex{}, signIns: map[string]signingIn{}}
}

// commit runs fn in a transaction, and says that something changed.
func (s *Service) commit(ctx context.Context, fn func(ctx context.Context) error) error {
	return core.Commit(ctx, s.tx, s.pub, func(ctx context.Context) error {
		core.OutboxFrom(ctx).Publish(core.LiveEvent{Kind: core.LiveMCPUpdated})
		return fn(ctx)
	})
}

// Registry is all there is, without the secrets.
type Registry struct {
	Servers     []Server     `json:"servers"`
	Assignments []Assignment `json:"assignments"`
}

func (s *Service) Registry(ctx context.Context) (Registry, error) {
	var r Registry
	var err error
	if r.Servers, err = s.store.ListMCPServers(ctx); err != nil {
		return r, err
	}
	r.Assignments, err = s.store.ListMCPAssignments(ctx)
	return r, err
}

// Search looks for servers in the public registry.
func (s *Service) Search(ctx context.Context, query string) ([]Found, error) {
	ctx, cancel := context.WithTimeout(ctx, lookTimeout)
	defer cancel()
	return s.client.Search(ctx, strings.TrimSpace(query))
}

// Add keeps a server once it answers. One that wants a sign-in is kept
// too, to be signed in to next. None of its tools is allowed yet.
func (s *Service) Add(ctx context.Context, in Server, secret string) (Server, error) {
	srv := Server{ProjectID: in.ProjectID, Name: strings.TrimSpace(in.Name), URL: strings.TrimSpace(in.URL), Auth: in.Auth, Header: strings.TrimSpace(in.Header)}
	secret = strings.TrimSpace(secret)
	if err := checkURL(srv.URL); err != nil {
		return srv, err
	}
	if err := srv.check(secret != ""); err != nil {
		return srv, err
	}
	if err := s.free(ctx, srv); err != nil {
		return srv, err
	}
	offers, err := s.look(ctx, srv, secret)
	switch {
	case errors.Is(err, ErrSignIn) && srv.Auth != Header:
		srv.Auth, srv.Error = OAuth, ErrSignIn.Error()
	case errors.Is(err, ErrSignIn):
		return srv, fmt.Errorf("the server refuses the token: %w", core.ErrInvalid)
	case err != nil:
		return srv, fmt.Errorf("%w: %w", err, core.ErrInvalid)
	}
	srv.CheckedAt = s.now()
	err = s.commit(ctx, func(ctx context.Context) error {
		if err := s.store.CreateMCPServer(ctx, &srv); err != nil {
			return err
		}
		if err := s.store.PutMCPSecret(ctx, srv.ID, secret); err != nil {
			return err
		}
		if err := s.store.PutMCPTools(ctx, srv.ID, merge(nil, offers)); err != nil {
			return err
		}
		srv, err = s.store.GetMCPServer(ctx, srv.ID)
		return err
	})
	return srv, err
}

// check says whether a server can be kept as it is, filling in the header
// a token goes in.
func (srv *Server) check(secret bool) error {
	if !serverName.MatchString(srv.Name) {
		return fmt.Errorf("a server's name has lower-case letters, digits, - and _, at most 40: %w", core.ErrInvalid)
	}
	if srv.Name == "uniflow" {
		return fmt.Errorf("uniflow is the name of uniflow's own tools: %w", core.ErrInvalid)
	}
	switch srv.Auth {
	case None, OAuth:
		srv.Header = ""
		return nil
	case Header:
		if srv.Header == "" {
			srv.Header = "Authorization"
		}
		if !headerName.MatchString(srv.Header) {
			return fmt.Errorf("%q is not a header's name: %w", srv.Header, core.ErrInvalid)
		}
		if !secret {
			return fmt.Errorf("give the token: %w", core.ErrInvalid)
		}
		return nil
	}
	return fmt.Errorf("uniflow does not know the sign-in %q: %w", srv.Auth, core.ErrInvalid)
}

// free says whether no other server has srv's name.
func (s *Service) free(ctx context.Context, srv Server) error {
	srvs, err := s.store.ListMCPServers(ctx)
	if err != nil {
		return err
	}
	for _, o := range srvs {
		if o.Name == srv.Name && o.ID != srv.ID {
			return fmt.Errorf("there is a server %s already, here or in another project: give this one another name: %w", srv.Name, core.ErrConflict)
		}
	}
	return nil
}

func checkURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.Scheme != "https" && u.Scheme != "http" {
		return fmt.Errorf("the address of an MCP server is a https:// URL: %w", core.ErrInvalid)
	}
	if u.User != nil {
		return fmt.Errorf("the URL has credentials in it: give the token separately: %w", core.ErrInvalid)
	}
	return nil
}

// Change renames a server, or changes how uniflow signs in to it: an empty
// secret keeps the one there is. Its address stays, so that a secret never
// goes to another.
func (s *Service) Change(ctx context.Context, in Server, secret string) error {
	secret = strings.TrimSpace(secret)
	if err := s.commit(ctx, func(ctx context.Context) error {
		srv, err := s.store.LockMCPServer(ctx, in.ID)
		if err != nil {
			return err
		}
		kept := srv.HasSecret && srv.Auth == in.Auth
		srv.Name, srv.Auth, srv.Header = strings.TrimSpace(in.Name), in.Auth, strings.TrimSpace(in.Header)
		if err := srv.check(kept || secret != ""); err != nil {
			return err
		}
		if err := s.free(ctx, srv); err != nil {
			return err
		}
		if err := s.store.UpdateMCPServer(ctx, srv); err != nil {
			return err
		}
		if srv.Auth != Header {
			secret = "" // signing in gives it
		}
		if kept && secret == "" {
			return nil
		}
		return s.store.PutMCPSecret(ctx, srv.ID, secret)
	}); err != nil {
		return err
	}
	return s.Check(ctx, in.ID)
}

func (s *Service) Remove(ctx context.Context, id int64) error {
	return s.commit(ctx, func(ctx context.Context) error { return s.store.DeleteMCPServer(ctx, id) })
}

// Share lets every project see a project's server. What it was given to
// stays.
func (s *Service) Share(ctx context.Context, id int64) error {
	return s.commit(ctx, func(ctx context.Context) error {
		srv, err := s.store.LockMCPServer(ctx, id)
		if err != nil {
			return err
		}
		srv.ProjectID = 0
		return s.store.UpdateMCPServer(ctx, srv)
	})
}

// Allow makes the tools agents may use those named, as the person saw
// them: by name, the hash each had. All others are refused.
func (s *Service) Allow(ctx context.Context, id int64, allowed map[string]string) error {
	return s.commit(ctx, func(ctx context.Context) error {
		srv, err := s.store.LockMCPServer(ctx, id)
		if err != nil {
			return err
		}
		n := 0
		for i, t := range srv.Tools {
			hash, ok := allowed[t.Name]
			t.Decided, t.Allowed, t.Was = true, "", ""
			if ok {
				n++
				if hash != t.Hash {
					return fmt.Errorf("the tool %s has changed: look at it again: %w", t.Name, core.ErrConflict)
				}
				t.Allowed, t.Was = t.Hash, t.Description
			}
			srv.Tools[i] = t
		}
		if n != len(allowed) {
			return fmt.Errorf("the server no longer has some of these tools: look at them again: %w", core.ErrConflict)
		}
		return s.store.PutMCPTools(ctx, id, srv.Tools)
	})
}

// Run checks the servers now and every so often, until ctx ends.
func (s *Service) Run(ctx context.Context) {
	t := time.NewTicker(checkEvery)
	defer t.Stop()
	for {
		srvs, err := s.store.ListMCPServers(ctx)
		if err != nil {
			s.log.Error("list MCP servers", "err", err)
		}
		for _, srv := range srvs {
			if err := s.Check(ctx, srv.ID); err != nil && ctx.Err() == nil {
				s.log.Warn("check MCP server", "server", srv.Name, "err", err)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Check looks at the tools a server has now. A new tool, and one that is
// not what the person allowed, waits for them; agents do without it until
// then. When the server cannot be reached, its tools stay as they were and
// it says why.
func (s *Service) Check(ctx context.Context, id int64) error {
	srv, err := s.store.GetMCPServer(ctx, id)
	if err != nil {
		return err
	}
	var offers []Offer
	secret, err := s.secret(ctx, srv)
	if err == nil {
		offers, err = s.look(ctx, srv, secret)
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return s.commit(ctx, func(ctx context.Context) error {
		cur, lerr := s.store.LockMCPServer(ctx, id)
		if errors.Is(lerr, core.ErrNotFound) {
			return nil // removed meanwhile
		}
		if lerr != nil {
			return lerr
		}
		cur.CheckedAt, cur.Error = s.now(), ""
		if err != nil {
			cur.Error = err.Error()
			if errors.Is(err, ErrSignIn) {
				cur.Error = ErrSignIn.Error()
				if cur.Auth == Header {
					cur.Error = "the server refuses the token"
				}
				if cur.Auth == None {
					cur.Auth = OAuth
				}
			}
			return s.store.UpdateMCPServer(ctx, cur)
		}
		if err := s.store.UpdateMCPServer(ctx, cur); err != nil {
			return err
		}
		return s.store.PutMCPTools(ctx, id, merge(cur.Tools, offers))
	})
}

func (s *Service) look(ctx context.Context, srv Server, secret string) ([]Offer, error) {
	if srv.Auth == OAuth && secret == "" {
		return nil, ErrSignIn
	}
	ctx, cancel := context.WithTimeout(ctx, lookTimeout)
	defer cancel()
	return s.client.Tools(ctx, srv.access(secret))
}

func (srv Server) access(secret string) Access {
	return Access{URL: srv.URL, Auth: srv.Auth, Header: srv.Header, Secret: secret}
}

// merge is what a server offers now, with what the person said to it
// before.
func merge(had []Tool, offers []Offer) []Tool {
	out := make([]Tool, 0, len(offers))
	for _, o := range offers {
		if slices.ContainsFunc(out, func(t Tool) bool { return t.Name == o.Name }) {
			continue
		}
		t := Tool{Offer: o, Hash: o.Hash()}
		for _, h := range had {
			if h.Name == o.Name {
				t.Allowed, t.Was, t.Decided = h.Allowed, h.Was, h.Decided
			}
		}
		out = append(out, t)
	}
	return out
}

// Assign gives a server to a persona, a team, or a persona in one project;
// or changes which tools of it they have.
func (s *Service) Assign(ctx context.Context, a Assignment) (Assignment, error) {
	a.ID = 0
	if a.Persona == "" && a.ProjectID == 0 {
		return a, fmt.Errorf("give it to a persona, a project or both: %w", core.ErrInvalid)
	}
	err := s.commit(ctx, func(ctx context.Context) error {
		srv, err := s.store.GetMCPServer(ctx, a.ServerID)
		if err != nil {
			return err
		}
		if srv.ProjectID != 0 && srv.ProjectID != a.ProjectID {
			return fmt.Errorf("only its own project sees it: make it global first: %w", core.ErrInvalid)
		}
		if a.Tools != nil && len(a.Tools) == 0 {
			return fmt.Errorf("choose a tool, or take the server away: %w", core.ErrInvalid)
		}
		for _, name := range a.Tools {
			if !slices.ContainsFunc(srv.Tools, func(t Tool) bool { return t.Name == name }) {
				return fmt.Errorf("%s has no tool %s: %w", srv.Name, name, core.ErrInvalid)
			}
		}
		return s.store.PutMCPAssignment(ctx, &a)
	})
	return a, err
}

func (s *Service) Unassign(ctx context.Context, id int64) error {
	return s.commit(ctx, func(ctx context.Context) error { return s.store.DeleteMCPAssignment(ctx, id) })
}
