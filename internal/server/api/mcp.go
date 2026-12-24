package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/mcps"
)

// signedInPath is where a server's sign-in page sends the browser back to.
const signedInPath = "/api/mcp/signed-in"

// mcpRoutes are the MCP servers, who works with them, and the gateway runs
// reach them through.
func (a *API) mcpRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/mcp", handle(func(r *http.Request) (any, error) { return a.MCPs.Registry(r.Context()) }))
	mux.HandleFunc("GET /api/mcp/search", handle(func(r *http.Request) (any, error) {
		return a.MCPs.Search(r.Context(), r.URL.Query().Get("q"))
	}))

	type server struct {
		mcps.Server
		Secret string `json:"secret"`
	}
	mux.HandleFunc("POST /api/mcp/servers", handle(func(r *http.Request) (any, error) {
		var in server
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		return a.MCPs.Add(r.Context(), in.Server, in.Secret)
	}))
	mux.HandleFunc("PUT /api/mcp/servers/{id}", byID(func(r *http.Request, id int64) (any, error) {
		var in server
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		in.ID = id
		return nil, a.MCPs.Change(r.Context(), in.Server, in.Secret)
	}))
	mux.HandleFunc("DELETE /api/mcp/servers/{id}", byID(func(r *http.Request, id int64) (any, error) {
		return nil, a.MCPs.Remove(r.Context(), id)
	}))
	mux.HandleFunc("POST /api/mcp/servers/{id}/check", byID(func(r *http.Request, id int64) (any, error) {
		return nil, a.MCPs.Check(r.Context(), id)
	}))
	mux.HandleFunc("POST /api/mcp/servers/{id}/share", byID(func(r *http.Request, id int64) (any, error) {
		return nil, a.MCPs.Share(r.Context(), id)
	}))
	mux.HandleFunc("PUT /api/mcp/servers/{id}/tools", byID(func(r *http.Request, id int64) (any, error) {
		allowed := map[string]string{}
		if err := decode(r, &allowed); err != nil {
			return nil, err
		}
		return nil, a.MCPs.Allow(r.Context(), id, allowed)
	}))
	mux.HandleFunc("POST /api/mcp/servers/{id}/sign-in", byID(func(r *http.Request, id int64) (any, error) {
		// The address the person has uniflow open at, as their browser
		// says it: a proxy may be in front of this one.
		origin := r.Header.Get("Origin")
		if u, err := url.Parse(origin); err != nil || u.Host == "" {
			return nil, fmt.Errorf("sign in from the web UI: %w", core.ErrInvalid)
		}
		page, err := a.MCPs.SignIn(r.Context(), id, origin+signedInPath)
		return map[string]string{"url": page}, err
	}))
	mux.HandleFunc("GET "+signedInPath, a.signedIn)

	mux.HandleFunc("PUT /api/mcp/assignments", handle(func(r *http.Request) (any, error) {
		var as mcps.Assignment
		if err := decode(r, &as); err != nil {
			return nil, err
		}
		return a.MCPs.Assign(r.Context(), as)
	}))
	mux.HandleFunc("DELETE /api/mcp/assignments/{id}", byID(func(r *http.Request, id int64) (any, error) {
		return nil, a.MCPs.Unassign(r.Context(), id)
	}))

	mux.HandleFunc("GET /api/runs/{id}/mcp", byID(func(r *http.Request, id int64) (any, error) {
		given, err := a.MCPs.Given(r.Context(), id)
		return append([]mcps.Given{}, given...), err
	}))
	mux.Handle(protocol.RunMCPPath, a.mcpGateway())
}

// signedIn takes the browser back from a server's sign-in page to where
// the person was.
func (a *API) signedIn(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	refusal := strings.TrimSpace(q.Get("error") + " " + q.Get("error_description"))
	srv, err := a.MCPs.SignedIn(r.Context(), q.Get("state"), q.Get("code"), q.Get("iss"), refusal)
	back := "/knowledge"
	if srv.ProjectID != 0 {
		back = fmt.Sprintf("/projects/%d/knowledge", srv.ProjectID)
	}
	v := url.Values{"kind": {"mcp"}}
	if err != nil {
		a.Log.Warn("sign in to MCP server", "server", srv.Name, "err", err)
		v.Set("error", err.Error())
	} else {
		v.Set("server", fmt.Sprint(srv.ID))
	}
	http.Redirect(w, r, back+"?"+v.Encode(), http.StatusSeeOther)
}

// worker is the worker a request comes from, "" when it is none the
// person approved.
func (a *API) worker(r *http.Request) string {
	cred, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	worker, secret, _ := strings.Cut(cred, ":")
	if approved, err := a.Runs.AuthenticateWorker(r.Context(), worker, secret); err != nil || !approved {
		return ""
	}
	return worker
}

type gatewayKey struct{}

// mcpGateway is a run's MCP server, as its worker passes the agent on to
// it: of the real one's tools it has those the person allows, and calls
// them with a secret the worker never sees.
func (a *API) mcpGateway() http.Handler {
	h := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		s, _ := r.Context().Value(gatewayKey{}).(*mcp.Server)
		return s
	}, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true, DisableLocalhostProtection: true})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		worker := a.worker(r)
		if worker == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		run, err := pathID(r, "id")
		if err != nil {
			fail(w, err)
			return
		}
		name := r.PathValue("server")
		tools, err := a.Runs.MCPTools(r.Context(), worker, run, name)
		if err != nil {
			fail(w, err)
			return
		}
		s := mcp.NewServer(&mcp.Implementation{Name: name, Version: "1"}, &mcp.ServerOptions{Capabilities: &mcp.ServerCapabilities{Tools: &mcp.ToolCapabilities{}}})
		for _, t := range tools {
			offer(s, t, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
				res, err := a.Runs.MCPCall(ctx, worker, run, name, t.Name, req.Params.Arguments)
				if err != nil {
					return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}, nil
				}
				var out mcp.CallToolResult
				if err := json.Unmarshal(res.Raw, &out); err != nil {
					return nil, fmt.Errorf("the result of %s: %w", t.Name, err)
				}
				return &out, nil
			})
		}
		h.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), gatewayKey{}, s)))
	})
}

// offer adds a tool as its server describes it. A schema the SDK does not
// take is left open: the server checks the arguments in any case.
func offer(s *mcp.Server, t mcps.Tool, h mcp.ToolHandler) {
	tool := &mcp.Tool{Name: t.Name, Title: t.Title, Description: t.Description, InputSchema: t.InputSchema, Annotations: &mcp.ToolAnnotations{ReadOnlyHint: t.ReadOnly}}
	if err := try(func() { s.AddTool(tool, h) }); err != nil {
		tool.InputSchema = json.RawMessage(`{"type":"object"}`)
		s.AddTool(tool, h)
	}
}

func try(f func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = errors.New(fmt.Sprint(r))
		}
	}()
	f()
	return nil
}
