package mcps

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/bitbyone/uniflow/internal/server/core"
)

// Give settles which servers a run of a persona in a project gets, keeps
// them as the run's, and says what to add to its prompt. Of a server given
// more than once, the assignment given most narrowly says the tools. A
// server without a tool to give, or not signed in to, is left out.
func (s *Service) Give(ctx context.Context, runID int64, persona string, projectID int64) ([]Given, string, error) {
	r, err := s.Registry(ctx)
	if err != nil {
		return nil, "", err
	}
	given := []Given{}
	for _, srv := range r.Servers {
		var by *Assignment
		for _, a := range r.Assignments {
			if a.ServerID == srv.ID && (a.Persona == "" || a.Persona == persona) && (a.ProjectID == 0 || a.ProjectID == projectID) &&
				(by == nil || a.narrow() > by.narrow()) {
				by = &a
			}
		}
		if by == nil {
			continue
		}
		g := Given{ServerID: srv.ID, Name: srv.Name, Tools: by.gives(srv)}
		if len(g.Tools) == 0 || srv.Auth != None && !srv.HasSecret {
			s.log.Warn("MCP server left out", "run", runID, "server", srv.Name)
			continue
		}
		given = append(given, g)
	}
	if err := s.store.PutRunMCP(ctx, runID, given); err != nil {
		return nil, "", err
	}
	if len(given) == 0 {
		return given, "", nil
	}
	var b strings.Builder
	b.WriteString("\n\n# Your MCP servers\nBesides uniflow, your session has these MCP servers. Use their tools directly; there is nothing to sign in to.")
	for _, g := range given {
		fmt.Fprintf(&b, "\n- `%s`: %s", g.Name, strings.Join(g.Tools, ", "))
	}
	return given, b.String(), nil
}

// Given is what a run got.
func (s *Service) Given(ctx context.Context, runID int64) ([]Given, error) {
	return s.store.ListRunMCP(ctx, runID)
}

// RunTools are the tools a run may use of a server it was given: those it
// was given that the person still allows.
func (s *Service) RunTools(ctx context.Context, runID int64, server string) ([]Tool, error) {
	_, tools, err := s.given(ctx, runID, server)
	return tools, err
}

func (s *Service) given(ctx context.Context, runID int64, server string) (Server, []Tool, error) {
	given, err := s.store.ListRunMCP(ctx, runID)
	if err != nil {
		return Server{}, nil, err
	}
	for _, g := range given {
		if g.Name == server && g.ServerID != 0 {
			srv, err := s.store.GetMCPServer(ctx, g.ServerID)
			return srv, slices.DeleteFunc(srv.usable(), func(t Tool) bool { return !slices.Contains(g.Tools, t.Name) }), err
		}
	}
	return Server{}, nil, fmt.Errorf("run %d has no MCP server %q: %w", runID, server, core.ErrNotFound)
}

// Call calls a tool of a server for a run, if RunTools has it.
func (s *Service) Call(ctx context.Context, runID int64, server, tool string, args json.RawMessage) (Result, error) {
	srv, tools, err := s.given(ctx, runID, server)
	if err != nil {
		return Result{}, err
	}
	if !slices.ContainsFunc(tools, func(t Tool) bool { return t.Name == tool }) {
		return Result{}, fmt.Errorf("the person does not allow you the tool %s of %s: %w", tool, server, core.ErrInvalid)
	}
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	secret, err := s.secret(ctx, srv)
	if err != nil {
		return Result{}, s.refusal(ctx, srv, err)
	}
	res, err := s.client.Call(ctx, srv.access(secret), tool, args)
	if err != nil {
		return Result{}, s.refusal(ctx, srv, err)
	}
	return res, nil
}

// refusal is why a call failed, for the agent. A sign-in that ran out
// shows on the server, for the person.
func (s *Service) refusal(ctx context.Context, srv Server, err error) error {
	if !errors.Is(err, ErrSignIn) {
		return fmt.Errorf("%s: %w", srv.Name, err)
	}
	if cerr := s.commit(ctx, func(ctx context.Context) error {
		cur, err := s.store.LockMCPServer(ctx, srv.ID)
		if err != nil {
			return err
		}
		cur.Error = ErrSignIn.Error()
		return s.store.UpdateMCPServer(ctx, cur)
	}); cerr != nil {
		s.log.Warn("note a sign-in that ran out", "server", srv.Name, "err", cerr)
	}
	return fmt.Errorf("uniflow is no longer signed in to %s: tell the person to sign in again under Knowledge, MCP: %w", srv.Name, err)
}
