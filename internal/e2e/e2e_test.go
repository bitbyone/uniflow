// Package e2e runs the whole loop in one process: the server on the
// in-memory store, a worker with the demo agent, over real WebSocket and
// MCP connections. It is the contract of what uniflow does end to end.
package e2e

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/bitbyone/uniflow/internal/server/core/blocks"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/app"
	"github.com/bitbyone/uniflow/internal/server/core/fleet"
	"github.com/bitbyone/uniflow/internal/server/core/mcps"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/core/threads"
	"github.com/bitbyone/uniflow/internal/server/store/memstore"
	"github.com/bitbyone/uniflow/internal/worker/bridge"
)

func TestAThreadGoesFromTheFirstMessageToDone(t *testing.T) {
	sys := start(t)
	thread, err := sys.d.Threads.Open(sys.ctx, threads.NewThread{ProjectID: sys.project.ID, Text: "Build a demo", By: "jan"})
	if err != nil {
		t.Fatal(err)
	}

	// The demo agent asks before it works.
	sys.waitFor(t, "the agent's question", func() bool { return sys.state(thread.ID) == threads.StateWaitingHuman })
	q := sys.openQuestion(t, thread.ID)
	if err := sys.d.Threads.Answer(sys.ctx, q.ID, "Go ahead", "jan"); err != nil {
		t.Fatal(err)
	}
	// While it works, a message from the person reaches it.
	if _, err := sys.d.Threads.Post(sys.ctx, thread.ID, "Mind the tests", "jan", ""); err != nil {
		t.Fatal(err)
	}

	sys.waitFor(t, "the thread to be done", func() bool { return sys.state(thread.ID) == threads.StateDone })
	ms, _ := sys.d.Threads.Messages(sys.ctx, thread.ID, 0)
	summary := ms[len(ms)-1].Text
	if !strings.Contains(summary, "Go ahead") || !strings.Contains(summary, "Mind the tests") {
		t.Fatalf("summary %q lacks the answer or the message", summary)
	}
	var diagram bool
	for _, m := range ms {
		diagram = diagram || len(m.Attachments) > 0 || strings.Contains(m.Text, "flowchart")
	}
	if !diagram {
		t.Error("the agent's diagram is not in the thread")
	}
	sys.waitFor(t, "the worker to free its slot", func() bool {
		w, err := sys.d.Fleet.Get(sys.ctx, "w1")
		return err == nil && len(w.Status.Running) == 0
	})
}

func TestAnAgentCallsAnMCPServerWithASecretItNeverSees(t *testing.T) {
	sys := start(t)
	var seen []string
	s := mcp.NewServer(&mcp.Implementation{Name: "tracker", Version: "1"}, nil)
	tool := func(name string) {
		mcp.AddTool(s, &mcp.Tool{Name: name, Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}, func(_ context.Context, r *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
			seen = append(seen, name+" "+r.Extra.Header.Get("X-Key"))
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "three issues"}}}, nil, nil
		})
	}
	tool("a_hidden")
	tool("list_issues")
	remote := httptest.NewServer(mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return s }, nil))
	t.Cleanup(remote.Close)
	srv, err := sys.d.MCPs.Add(sys.ctx, mcps.Server{Name: "tracker", URL: remote.URL, Auth: mcps.Header, Header: "X-Key"}, "the token")
	if err != nil {
		t.Fatal(err)
	}
	if err := sys.d.MCPs.Allow(sys.ctx, srv.ID, map[string]string{"list_issues": srv.Tools[1].Hash}); err != nil {
		t.Fatal(err)
	}
	if _, err := sys.d.Blocks.Apply(sys.ctx, blocks.Change{
		Blocks: []blocks.Block{{ID: -1, Kind: blocks.MCP, ServerID: srv.ID, ProjectID: sys.project.ID}},
		Lists:  []blocks.List{{Level: blocks.Level{ProjectID: sys.project.ID}, Blocks: []int64{-1}}},
	}); err != nil {
		t.Fatal(err)
	}

	thread, err := sys.d.Threads.Open(sys.ctx, threads.NewThread{ProjectID: sys.project.ID, Text: "Look at the issues", By: "jan"})
	if err != nil {
		t.Fatal(err)
	}
	sys.waitFor(t, "the agent's question", func() bool { return sys.state(thread.ID) == threads.StateWaitingHuman })
	if err := sys.d.Threads.Answer(sys.ctx, sys.openQuestion(t, thread.ID).ID, "Go ahead", "jan"); err != nil {
		t.Fatal(err)
	}
	sys.waitFor(t, "the thread to be done", func() bool { return sys.state(thread.ID) == threads.StateDone })

	if !slices.Equal(seen, []string{"list_issues the token"}) {
		t.Fatalf("the server saw %q", seen)
	}
	es, err := sys.d.Threads.Events(sys.ctx, thread.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(es, func(e threads.Event) bool {
		return strings.HasPrefix(e.Summary, "tracker/list_issues") && strings.Contains(string(e.Data), "three issues")
	}) {
		t.Fatalf("the call is not in the thread's log: %+v", es)
	}
}

type system struct {
	ctx     context.Context
	d       *app.Domain
	project projects.Project
}

func start(t *testing.T) *system {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	st := memstore.New()
	srv, err := app.New(ctx, st, fstest.MapFS{}, log)
	if err != nil {
		t.Fatal(err)
	}
	api := httptest.NewServer(srv.Handler)
	t.Cleanup(api.Close)
	go srv.Domain.Runs.Run(ctx)
	p, err := srv.Domain.Projects.Save(ctx, projects.Project{Name: "demo", Env: "dev", Persona: "engineer",
		Repos: []projects.Repo{{URL: "https://example.com/demo.git", BaseBranch: "main"}}})
	if err != nil {
		t.Fatal(err)
	}

	// As the person does it: register the worker, approve it in the web
	// UI, set it to the demo runner, start it.
	id := bridge.Identity{ServerURL: api.URL, WorkerID: "w1", Secret: "0123456789abcdef0123456789abcdef", Hostname: "test"}
	if err := bridge.Register(ctx, api.URL, protocol.Register{WorkerID: id.WorkerID, Hostname: "test", Secret: id.Secret}); err != nil {
		t.Fatal(err)
	}
	if err := srv.Domain.Fleet.Approve(ctx, "w1"); err != nil {
		t.Fatal(err)
	}
	set := fleet.DefaultSettings()
	set.Runner, set.Slots, set.MCPListen, set.HeartbeatSeconds, set.DemoStepMillis = protocol.RunnerDemo, 1, "127.0.0.1:0", 1, 300
	if err := srv.Domain.Fleet.Configure(ctx, "w1", set); err != nil {
		t.Fatal(err)
	}
	b := bridge.New(id, t.TempDir(), log)
	t.Cleanup(b.Close)
	go b.Run(ctx)
	return &system{ctx: ctx, d: srv.Domain, project: p}
}

func (s *system) state(id int64) threads.State {
	t, _ := s.d.Threads.Get(s.ctx, id)
	return t.State
}

func (s *system) openQuestion(t *testing.T, threadID int64) threads.Question {
	t.Helper()
	qs, _ := s.d.Threads.Questions(s.ctx, threadID)
	for _, q := range qs {
		if q.Open() {
			return q
		}
	}
	t.Fatal("no open question")
	return threads.Question{}
}

func (s *system) waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
