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

// Choice is a server given to a persona in a project, and what of it the
// persona gets.
type Choice struct {
	Given
	// Assignments give it, the narrowest, which says the tools, first.
	Assignments []int64 `json:"assignments"`
	// Allowed is how many of its tools the person allows.
	Allowed int `json:"allowed"`
	// LeftOut is why the persona does not get it, "" when it does.
	LeftOut string `json:"left_out"`
	// Tokens are about what its tools take as an agent is told of them;
	// ByTool is that of each allowed tool.
	Tokens int64            `json:"tokens"`
	ByTool map[string]int64 `json:"by_tool"`
}

// Brief is all a persona gets in a project.
type Brief struct {
	// Choices holds also the servers left out.
	Choices []Choice
	// Prompt is what to add to the prompt.
	Prompt string
	// Tokens are about what the tools of them all take.
	Tokens int64
}

// Given are the servers it gets.
func (b Brief) Given() []Given {
	out := []Given{}
	for _, c := range b.Choices {
		if c.LeftOut == "" {
			out = append(out, c.Given)
		}
	}
	return out
}

// Brief settles which servers a run of a persona in a project would get
// now. Of a server given more than once, the assignment given most
// narrowly says the tools. A server without a tool to give, or not signed
// in to, is left out.
func (s *Service) Brief(ctx context.Context, persona string, projectID int64) (Brief, error) {
	r, err := s.Registry(ctx)
	if err != nil {
		return Brief{}, err
	}
	b := Brief{}
	for _, srv := range r.Servers {
		var as []Assignment
		for _, a := range r.Assignments {
			if a.ServerID == srv.ID && (a.Persona == "" || a.Persona == persona) && (a.ProjectID == 0 || a.ProjectID == projectID) {
				as = append(as, a)
			}
		}
		if len(as) == 0 {
			continue
		}
		slices.SortStableFunc(as, func(a, b Assignment) int { return b.narrow() - a.narrow() })
		c := choice(srv, as)
		b.Choices = append(b.Choices, c)
		if c.LeftOut == "" {
			b.Tokens += c.Tokens
			b.Prompt += fmt.Sprintf("\n- `%s`: %s", c.Name, strings.Join(c.Tools, ", "))
		}
	}
	if b.Prompt != "" {
		b.Prompt = "\n\n# Your MCP servers\nBesides uniflow, your session has these MCP servers. Use their tools directly; there is nothing to sign in to." + b.Prompt
	}
	return b, nil
}

func choice(srv Server, as []Assignment) Choice {
	usable := srv.usable()
	c := Choice{Given: Given{ServerID: srv.ID, Name: srv.Name, Tools: as[0].gives(srv)}, Allowed: len(usable), ByTool: map[string]int64{}}
	for _, a := range as {
		c.Assignments = append(c.Assignments, a.ID)
	}
	for _, t := range usable {
		c.ByTool[t.Name] = core.Tokens(t.Name + t.Description + string(t.InputSchema))
	}
	for _, t := range c.Tools {
		c.Tokens += c.ByTool[t]
	}
	switch {
	case srv.Auth != None && !srv.HasSecret:
		c.LeftOut = "uniflow is not signed in to it"
	case len(usable) == 0:
		c.LeftOut = "none of its tools is allowed"
	case len(c.Tools) == 0:
		c.LeftOut = "none of the tools chosen is allowed now"
	}
	return c
}

// Give keeps what a run gets.
func (s *Service) Give(ctx context.Context, runID int64, b Brief) error {
	for _, c := range b.Choices {
		if c.LeftOut != "" {
			s.log.Warn("MCP server left out", "run", runID, "server", c.Name, "why", c.LeftOut)
		}
	}
	return s.store.PutRunMCP(ctx, runID, b.Given())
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
