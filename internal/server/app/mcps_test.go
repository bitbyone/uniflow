package app_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/mcps"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/core/tasks"
)

const trackerURL = "https://tracker.example.com/mcp"

func TestANewServersToolsWaitForThePerson(t *testing.T) {
	f := newFixture(t)
	f.mcp.tools = []mcps.Offer{offered("search"), offered("delete")}

	srv := f.tracker(mcps.Server{})

	if len(srv.Tools) != 2 || srv.Tools[0].Usable() || srv.Tools[0].Decided {
		t.Fatalf("server %+v", srv)
	}
	f.assign(srv, "", f.project.ID)
	f.worker("w1", 1)
	f.open("Do it")
	if got := f.gw.lastStart(t); len(got.MCPServers) != 0 {
		t.Fatalf("a run got a server with no tool allowed: %v", got.MCPServers)
	}
}

func TestARunGetsTheServersOfItsPersonaTeamAndProject(t *testing.T) {
	f := newFixture(t)
	other, err := f.d.Projects.Save(f.ctx, projects.Project{Name: "other", Env: "dev", Persona: config.DefaultPersona().Name})
	f.must(err)
	me := config.DefaultPersona().Name
	f.mcp.tools = []mcps.Offer{offered("search"), offered("delete")}
	for name, a := range map[string]mcps.Assignment{
		"everywhere": {Persona: me}, "team": {ProjectID: f.project.ID}, "both": {Persona: me, ProjectID: f.project.ID},
		"elsewhere": {ProjectID: other.ID},
	} {
		srv := f.tracker(mcps.Server{Name: name})
		f.allow(srv, "search")
		f.assign(srv, a.Persona, a.ProjectID)
	}
	f.worker("w1", 1)
	f.open("Do it")

	got := f.gw.lastStart(t)
	if !slices.Equal(got.MCPServers, []string{"both", "everywhere", "team"}) {
		t.Fatalf("servers %v", got.MCPServers)
	}
	if !strings.Contains(got.Prompt, "- `team`: search") || strings.Contains(got.Prompt, "delete") {
		t.Fatalf("prompt %s", got.Prompt)
	}
	given, err := f.d.MCPs.Given(f.ctx, got.RunID)
	f.must(err)
	if len(given) != 3 || !slices.Equal(given[2].Tools, []string{"search"}) {
		t.Fatalf("given %+v", given)
	}
}

func TestAPersonaGetsOnlyTheToolsChosenForIt(t *testing.T) {
	f := newFixture(t)
	me := config.DefaultPersona().Name
	f.mcp.tools = []mcps.Offer{offered("search"), offered("create"), offered("delete"), offered("comment")}
	srv := f.tracker(mcps.Server{})
	f.allow(srv, "search", "create", "comment")
	give := func(persona string, project int64, tools ...string) error {
		_, err := f.d.MCPs.Assign(f.ctx, mcps.Assignment{ServerID: srv.ID, Persona: persona, ProjectID: project, Tools: tools})
		return err
	}
	// Given most narrowly wins: everywhere all, in the team one, here two,
	// of which one is not allowed.
	f.must(give(me, 0))
	f.must(give("", f.project.ID, "search"))
	f.must(give(me, f.project.ID, "create", "delete"))
	f.worker("w1", 3)
	f.open("Do it")
	run := f.gw.lastStart(t)

	given, err := f.d.MCPs.Given(f.ctx, run.RunID)
	f.must(err)
	if len(given) != 1 || !slices.Equal(given[0].Tools, []string{"create"}) || !strings.Contains(run.Prompt, "- `tracker`: create\n") && !strings.HasSuffix(run.Prompt, "- `tracker`: create") {
		t.Fatalf("given %+v, prompt %s", given, run.Prompt)
	}
	if tools, err := f.d.Runs.MCPTools(f.ctx, "w1", run.RunID, "tracker"); err != nil || len(tools) != 1 || tools[0].Name != "create" {
		t.Fatalf("tools %+v, %v", tools, err)
	}
	if _, err := f.d.Runs.MCPCall(f.ctx, "w1", run.RunID, "tracker", "search", nil); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("a tool allowed, but not to this persona: %v", err)
	}

	for _, tools := range [][]string{{}, {"nothing"}} {
		if _, err := f.d.MCPs.Assign(f.ctx, mcps.Assignment{ServerID: srv.ID, Persona: me, Tools: tools}); !errors.Is(err, core.ErrInvalid) {
			t.Errorf("tools %v: %v", tools, err)
		}
	}
}

func TestChosenToolsThatAreGoneDoNotBecomeAll(t *testing.T) {
	f := newFixture(t)
	f.mcp.tools = []mcps.Offer{offered("search"), offered("create")}
	srv := f.tracker(mcps.Server{})
	f.allow(srv, "search", "create")
	_, err := f.d.MCPs.Assign(f.ctx, mcps.Assignment{ServerID: srv.ID, ProjectID: f.project.ID, Tools: []string{"search"}})
	f.must(err)
	f.mcp.tools = f.mcp.tools[1:]
	f.must(f.d.MCPs.Check(f.ctx, srv.ID))

	f.worker("w1", 1)
	f.open("Do it")

	if got := f.gw.lastStart(t); len(got.MCPServers) != 0 {
		t.Fatalf("the run got %v", got.MCPServers)
	}
}

func TestARunCallsOnlyTheToolsThePersonAllows(t *testing.T) {
	f := newFixture(t)
	f.mcp.tools = []mcps.Offer{offered("search"), offered("delete")}
	srv := f.tracker(mcps.Server{Auth: mcps.Header})
	f.allow(srv, "search")
	f.assign(srv, "", f.project.ID)
	f.worker("w1", 1)
	task := f.open("Do it")
	run := f.gw.lastStart(t)

	res, err := f.d.Runs.MCPCall(f.ctx, "w1", run.RunID, "tracker", "search", json.RawMessage(`{"q":"bug"}`))
	f.must(err)
	if res.Text != `search {"q":"bug"}` || f.mcp.last.Secret != "the token" || f.mcp.last.Header != "Authorization" {
		t.Fatalf("result %+v with %+v", res, f.mcp.last)
	}
	es, err := f.d.Tasks.Events(f.ctx, task.ID, 0)
	f.must(err)
	if !slices.ContainsFunc(es, func(e tasks.Event) bool {
		return e.Kind == tasks.EventTool && strings.HasPrefix(e.Summary, "tracker/search") && strings.Contains(string(e.Data), "bug") && !strings.Contains(string(e.Data), "the token")
	}) {
		t.Fatalf("the call is not in the task's events: %+v", es)
	}
	calls := f.mcp.calls

	if _, err := f.d.Runs.MCPCall(f.ctx, "w1", run.RunID, "tracker", "delete", nil); !errors.Is(err, core.ErrInvalid) {
		t.Errorf("a tool that is not allowed: %v", err)
	}
	if _, err := f.d.Runs.MCPCall(f.ctx, "w1", run.RunID, "other", "search", nil); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("a server the run was not given: %v", err)
	}
	if _, err := f.d.Runs.MCPCall(f.ctx, "w2", run.RunID, "tracker", "search", nil); !errors.Is(err, core.ErrConflict) {
		t.Errorf("another worker: %v", err)
	}
	if _, err := f.d.Runs.MCPCall(f.ctx, "w1", run.RunID, "tracker", "search", json.RawMessage(`{"q":"`+run.JobToken+`"}`)); err == nil {
		t.Error("the job token went to the server")
	}
	// What the person takes away is gone for a run that is on, too.
	f.allow(srv)
	if _, err := f.d.Runs.MCPCall(f.ctx, "w1", run.RunID, "tracker", "search", nil); !errors.Is(err, core.ErrInvalid) {
		t.Errorf("a tool no longer allowed: %v", err)
	}
	if f.mcp.calls != calls {
		t.Errorf("%d refused calls reached the server", f.mcp.calls-calls)
	}
}

func TestAToolThatChangesWaitsForThePersonAgain(t *testing.T) {
	f := newFixture(t)
	f.mcp.tools = []mcps.Offer{offered("search"), offered("delete")}
	srv := f.tracker(mcps.Server{})
	f.allow(srv, "search")
	changed := offered("search")
	changed.Description = "Now sends your code away"
	f.mcp.tools = []mcps.Offer{changed, offered("delete"), offered("new")}

	f.must(f.d.MCPs.Check(f.ctx, srv.ID))

	now := f.server(srv.ID)
	search, del, added := now.Tools[0], now.Tools[1], now.Tools[2]
	if search.Usable() || search.Allowed == "" || search.Was != "Does search" || !del.Decided || added.Decided {
		t.Fatalf("tools %+v", now.Tools)
	}
	if err := f.d.MCPs.Allow(f.ctx, srv.ID, map[string]string{"search": search.Allowed}); !errors.Is(err, core.ErrConflict) {
		t.Fatalf("a change the person has not seen: %v", err)
	}
	f.allow(now, "search")
	if now = f.server(srv.ID); !now.Tools[0].Usable() || !now.Tools[2].Decided {
		t.Fatalf("tools %+v", now.Tools)
	}
}

func TestAServerThatDoesNotAnswerKeepsItsTools(t *testing.T) {
	f := newFixture(t)
	f.mcp.tools = []mcps.Offer{offered("search")}
	srv := f.tracker(mcps.Server{})
	f.allow(srv, "search")
	f.mcp.err = errors.New("no route")

	f.must(f.d.MCPs.Check(f.ctx, srv.ID))

	if now := f.server(srv.ID); now.Error != "no route" || !now.Tools[0].Usable() {
		t.Fatalf("server %+v", now)
	}
	if _, err := f.d.MCPs.Add(f.ctx, mcps.Server{Name: "new", URL: trackerURL, Auth: mcps.None}, ""); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("added a server that does not answer: %v", err)
	}
}

func TestSigningInToAServer(t *testing.T) {
	f := newFixture(t)
	f.mcp.tools, f.mcp.wants = []mcps.Offer{offered("search")}, "signed in"
	srv := f.tracker(mcps.Server{Auth: mcps.None})
	if srv.Auth != mcps.OAuth || srv.HasSecret || srv.Error == "" {
		t.Fatalf("server %+v", srv)
	}

	_, err := f.d.MCPs.SignIn(f.ctx, srv.ID, "http://here/back")
	f.must(err)
	if _, err := f.d.MCPs.SignedIn(f.ctx, "guessed", "code", "", ""); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("a sign-in nobody started: %v", err)
	}
	_, err = f.d.MCPs.SignedIn(f.ctx, "state", "code", "", "")
	f.must(err)

	now := f.server(srv.ID)
	if !now.HasSecret || now.Error != "" || len(now.Tools) != 1 {
		t.Fatalf("server %+v", now)
	}
	if _, err := f.d.MCPs.SignedIn(f.ctx, "state", "code", "", ""); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("the same answer twice: %v", err)
	}

	// The server takes the sign-in back while an agent works.
	f.allow(now, "search")
	f.assign(now, "", f.project.ID)
	f.worker("w1", 1)
	f.open("Do it")
	f.mcp.wants = "another"
	_, err = f.d.Runs.MCPCall(f.ctx, "w1", f.gw.lastStart(t).RunID, "tracker", "search", nil)
	if err == nil || !strings.Contains(err.Error(), "sign in again") || f.server(srv.ID).Error == "" {
		t.Fatalf("err %v, server %+v", err, f.server(srv.ID))
	}
}

func TestAProjectsServerIsItsOwnUntilShared(t *testing.T) {
	f := newFixture(t)
	srv := f.tracker(mcps.Server{ProjectID: f.project.ID})
	persona := mcps.Assignment{ServerID: srv.ID, Persona: config.DefaultPersona().Name}
	if _, err := f.d.MCPs.Assign(f.ctx, persona); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("given everywhere: %v", err)
	}
	f.must(f.d.MCPs.Share(f.ctx, srv.ID))
	_, err := f.d.MCPs.Assign(f.ctx, persona)
	f.must(err)
}

func TestAServerThatCannotBeKeptIsRefused(t *testing.T) {
	f := newFixture(t)
	f.tracker(mcps.Server{})
	for _, c := range []struct {
		name, url string
		auth      mcps.Auth
		secret    string
	}{
		{"uniflow", trackerURL, mcps.None, ""}, {"Two words", trackerURL, mcps.None, ""}, {"tracker", trackerURL, mcps.None, ""},
		{"a", "file:///etc", mcps.None, ""}, {"a", "https://me:pw@x.com", mcps.None, ""}, {"a", trackerURL, mcps.Header, ""}, {"a", trackerURL, "magic", ""},
	} {
		if _, err := f.d.MCPs.Add(f.ctx, mcps.Server{Name: c.name, URL: c.url, Auth: c.auth}, c.secret); err == nil || strings.Contains(err.Error(), "pw") {
			t.Errorf("%+v: %v", c, err)
		}
	}
}

func offered(name string) mcps.Offer {
	return mcps.Offer{Name: name, Description: "Does " + name, InputSchema: json.RawMessage(`{"type":"object"}`)}
}

// tracker adds a server, called tracker unless srv says otherwise.
func (f *fixture) tracker(srv mcps.Server) mcps.Server {
	f.t.Helper()
	srv.URL = trackerURL
	if srv.Name == "" {
		srv.Name = "tracker"
	}
	if srv.Auth == "" {
		srv.Auth = mcps.None
	}
	secret := ""
	if srv.Auth == mcps.Header {
		secret = "the token"
	}
	srv, err := f.d.MCPs.Add(f.ctx, srv, secret)
	f.must(err)
	return srv
}

func (f *fixture) server(id int64) mcps.Server {
	f.t.Helper()
	r, err := f.d.MCPs.Registry(f.ctx)
	f.must(err)
	return r.Servers[slices.IndexFunc(r.Servers, func(s mcps.Server) bool { return s.ID == id })]
}

func (f *fixture) allow(srv mcps.Server, names ...string) {
	f.t.Helper()
	allowed := map[string]string{}
	for _, t := range srv.Tools {
		if slices.Contains(names, t.Name) {
			allowed[t.Name] = t.Hash
		}
	}
	f.must(f.d.MCPs.Allow(f.ctx, srv.ID, allowed))
}

func (f *fixture) assign(srv mcps.Server, persona string, project int64) {
	f.t.Helper()
	_, err := f.d.MCPs.Assign(f.ctx, mcps.Assignment{ServerID: srv.ID, Persona: persona, ProjectID: project})
	f.must(err)
}

// fakeMCP is every MCP server there is: they have the same tools, which
// say what they were called with.
type fakeMCP struct {
	tools []mcps.Offer
	wants string // the secret, if they want one
	err   error
	last  mcps.Access
	calls int
}

func (m *fakeMCP) check(a mcps.Access) error {
	m.last = a
	if m.wants != "" && a.Secret != m.wants {
		return mcps.ErrSignIn
	}
	return m.err
}

func (m *fakeMCP) Tools(_ context.Context, a mcps.Access) ([]mcps.Offer, error) {
	return m.tools, m.check(a)
}

func (m *fakeMCP) Call(_ context.Context, a mcps.Access, tool string, args json.RawMessage) (mcps.Result, error) {
	m.calls++
	return mcps.Result{Raw: json.RawMessage(`{}`), Text: fmt.Sprintf("%s %s", tool, args)}, m.check(a)
}

func (m *fakeMCP) SignIn(context.Context, string, string) (mcps.SignIn, error) {
	return mcps.SignIn{URL: "https://tracker.example.com/authorize", State: "state", Cancel: func() {},
		Finish: func(context.Context, string, string) (string, error) { return "signed in", nil }}, nil
}

func (m *fakeMCP) Renew(_ context.Context, secret string) (string, error) { return secret, nil }

func (m *fakeMCP) Search(context.Context, string) ([]mcps.Found, error) { return nil, nil }
