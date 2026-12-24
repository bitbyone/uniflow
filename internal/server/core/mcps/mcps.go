// Package mcps holds the MCP servers agents may work with: which there
// are, which of their tools the person allows, and who is given them. It
// calls them for the runs, with secrets that stay on the control plane
// (ADR 0023).
package mcps

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"
)

// Auth is how uniflow signs in to a server.
type Auth string

const (
	None Auth = "none"
	// Header sends a token the person gave in a header.
	Header Auth = "header"
	// OAuth signs in in the person's browser.
	OAuth Auth = "oauth"
)

// ErrSignIn is a server refusing uniflow for want of a (new) sign-in.
var ErrSignIn = errors.New("the server wants you to sign in")

// Server is a remote MCP server.
type Server struct {
	ID int64 `json:"id"`
	// ProjectID is the one project that sees it; 0 is every project.
	ProjectID int64 `json:"project_id"`
	// Name is what agents know it by; no two servers have the same.
	Name string `json:"name"`
	URL  string `json:"url"`
	Auth Auth   `json:"auth"`
	// Header is the header the token goes in, with Auth Header.
	Header string `json:"header"`
	// HasSecret says a token is set, or uniflow is signed in.
	HasSecret bool   `json:"has_secret"`
	Tools     []Tool `json:"tools"`
	// CheckedAt is when the tools were last looked at.
	CheckedAt time.Time `json:"checked_at"`
	// Error is why the last look failed; the tools stay as they were.
	Error     string    `json:"error"`
	CreatedAt time.Time `json:"created_at"`
}

// Offer is a tool as its server describes it.
type Offer struct {
	Name        string          `json:"name"`
	Title       string          `json:"title"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"input_schema"`
	// ReadOnly is the server's word that the tool changes nothing.
	ReadOnly bool `json:"read_only"`
}

// Hash tells a tool from what it was before.
func (o Offer) Hash() string {
	schema := o.InputSchema
	var v any
	if json.Unmarshal(schema, &v) == nil {
		schema, _ = json.Marshal(v) // the order of keys means nothing
	}
	h := sha256.New()
	fmt.Fprintf(h, "%q %q %q %t %s", o.Name, o.Title, o.Description, o.ReadOnly, schema)
	return hex.EncodeToString(h.Sum(nil))
}

// Tool is a tool of a server, and what the person said to it.
type Tool struct {
	Offer
	Hash string `json:"hash"`
	// Allowed is the hash of the tool as the person allowed it, "" when
	// they did not. Agents get the tool only while it is still that.
	Allowed string `json:"allowed"`
	// Was is the description the person allowed.
	Was string `json:"was"`
	// Decided says the person has seen the tool, and allowed it or not.
	Decided bool `json:"decided"`
}

// Usable says agents may use the tool as it is now.
func (t Tool) Usable() bool { return t.Allowed != "" && t.Allowed == t.Hash }

// usable are the tools agents may use.
func (s Server) usable() []Tool {
	var out []Tool
	for _, t := range s.Tools {
		if t.Usable() {
			out = append(out, t)
		}
	}
	return out
}

// Assignment gives a server to a persona in every project, to a project's
// whole team, or to a persona in one project.
type Assignment struct {
	ID        int64  `json:"id"`
	ServerID  int64  `json:"server_id"`
	Persona   string `json:"persona"`
	ProjectID int64  `json:"project_id"`
	// Tools are the only ones of the allowed tools it gives; nil is all of
	// them, those allowed later too.
	Tools []string `json:"tools"`
}

// narrow is how narrowly it is given: to a persona in a project, to a
// project's team, to a persona everywhere.
func (a Assignment) narrow() int {
	n := 0
	if a.ProjectID != 0 {
		n += 2
	}
	if a.Persona != "" {
		n++
	}
	return n
}

// gives are the tools it gives of its server now.
func (a Assignment) gives(srv Server) []string {
	var out []string
	for _, t := range srv.usable() {
		if a.Tools == nil || slices.Contains(a.Tools, t.Name) {
			out = append(out, t.Name)
		}
	}
	return out
}

// Given is a server a run got, with the tools it had then.
type Given struct {
	// ServerID is 0 once the server is gone.
	ServerID int64    `json:"server_id"`
	Name     string   `json:"name"`
	Tools    []string `json:"tools"`
}

// Store keeps it all; secrets sealed.
type Store interface {
	ListMCPServers(ctx context.Context) ([]Server, error)
	GetMCPServer(ctx context.Context, id int64) (Server, error)
	// LockMCPServer is GetMCPServer, holding the server until the
	// transaction ends.
	LockMCPServer(ctx context.Context, id int64) (Server, error)
	// CreateMCPServer and UpdateMCPServer leave the tools and the secret.
	CreateMCPServer(ctx context.Context, s *Server) error
	UpdateMCPServer(ctx context.Context, s Server) error
	DeleteMCPServer(ctx context.Context, id int64) error
	// PutMCPTools makes a server's tools these. An assignment no longer
	// gives those that are gone.
	PutMCPTools(ctx context.Context, serverID int64, tools []Tool) error

	MCPSecret(ctx context.Context, serverID int64) (string, error)
	PutMCPSecret(ctx context.Context, serverID int64, secret string) error

	ListMCPAssignments(ctx context.Context) ([]Assignment, error)
	// PutMCPAssignment creates one, or changes the tools of the one there
	// is of the server to the same persona and project.
	PutMCPAssignment(ctx context.Context, a *Assignment) error
	DeleteMCPAssignment(ctx context.Context, id int64) error

	// PutRunMCP keeps what a run gets, instead of what it had before.
	PutRunMCP(ctx context.Context, runID int64, given []Given) error
	ListRunMCP(ctx context.Context, runID int64) ([]Given, error)
}

// Access is what it takes to reach a server.
type Access struct {
	URL    string
	Auth   Auth
	Header string
	Secret string
}

// Result is what a tool gave back.
type Result struct {
	// Raw is the whole of it, an MCP CallToolResult.
	Raw json.RawMessage
	// Text is its text, for the task's log.
	Text   string
	Failed bool
}

// SignIn is a sign-in going on in the person's browser.
type SignIn struct {
	// URL is the page to sign in on; State comes back with the answer.
	URL, State string
	// Finish takes the answer and returns the secret to keep.
	Finish func(ctx context.Context, code, iss string) (string, error)
	Cancel func()
}

// Found is a server in the public registry.
type Found struct {
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Website     string `json:"website"`
	URL         string `json:"url"`
	// Header is the header it wants a token in, "" when it wants none.
	Header string `json:"header"`
	// Prefix goes before the token in the header, such as "Bearer ".
	Prefix string `json:"prefix"`
}

// Client speaks to MCP servers. Implemented by mcpclient.
type Client interface {
	Tools(ctx context.Context, a Access) ([]Offer, error)
	Call(ctx context.Context, a Access, tool string, args json.RawMessage) (Result, error)
	// SignIn starts signing in to the server at url; the person's browser
	// comes back to redirect.
	SignIn(ctx context.Context, url, redirect string) (SignIn, error)
	// Renew returns the secret of a sign-in, renewed if it is about to run
	// out.
	Renew(ctx context.Context, secret string) (string, error)
	// Search looks for servers in the public registry.
	Search(ctx context.Context, query string) ([]Found, error)
}
