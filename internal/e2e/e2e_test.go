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
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/app"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/core/tasks"
	"github.com/bitbyone/uniflow/internal/server/store/memstore"
	"github.com/bitbyone/uniflow/internal/worker/bridge"
	"github.com/bitbyone/uniflow/internal/worker/runner"
)

func TestATaskGoesFromTheFirstMessageToDone(t *testing.T) {
	sys := start(t)
	task, err := sys.d.Tasks.Open(sys.ctx, tasks.NewTask{ProjectID: sys.project.ID, Text: "Build a demo", By: "jan"})
	if err != nil {
		t.Fatal(err)
	}

	// The demo agent asks before it works.
	sys.waitFor(t, "the agent's question", func() bool { return sys.state(task.ID) == tasks.StateWaitingHuman })
	q := sys.openQuestion(t, task.ID)
	if err := sys.d.Tasks.Answer(sys.ctx, q.ID, "Go ahead", "jan"); err != nil {
		t.Fatal(err)
	}
	// While it works, a message from the person reaches it.
	if _, err := sys.d.Tasks.Post(sys.ctx, task.ID, "Mind the tests", "jan", ""); err != nil {
		t.Fatal(err)
	}

	sys.waitFor(t, "the task to be done", func() bool { return sys.state(task.ID) == tasks.StateDone })
	ms, _ := sys.d.Tasks.Messages(sys.ctx, task.ID, 0)
	summary := ms[len(ms)-1].Text
	if !strings.Contains(summary, "Go ahead") || !strings.Contains(summary, "Mind the tests") {
		t.Fatalf("summary %q lacks the answer or the message", summary)
	}
	var diagram bool
	for _, m := range ms {
		diagram = diagram || m.AttachmentID != nil || strings.Contains(m.Text, "flowchart")
	}
	if !diagram {
		t.Error("the agent's diagram is not in the thread")
	}
	sys.waitFor(t, "the worker to free its slot", func() bool {
		w, err := sys.d.Fleet.Get(sys.ctx, "w1")
		return err == nil && len(w.Running) == 0
	})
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

	srv, err := app.New(ctx, app.Config{WorkerToken: "secret"}, memstore.New(), fstest.MapFS{}, log)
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

	mux := http.NewServeMux()
	tools := httptest.NewServer(mux)
	t.Cleanup(tools.Close)
	b := bridge.New(bridge.Config{
		ServerURL: "ws" + strings.TrimPrefix(api.URL, "http") + "/api/workers/connect",
		Token:     "secret",
		Hello:     protocol.Hello{WorkerID: "w1", Slots: 1},
		Heartbeat: 50 * time.Millisecond,
	}, &runner.Demo{MCPURL: tools.URL + "/mcp", Step: 300 * time.Millisecond}, log)
	mux.Handle("/mcp", b.Tools())
	go b.Run(ctx)
	return &system{ctx: ctx, d: srv.Domain, project: p}
}

func (s *system) state(id int64) tasks.State {
	t, _ := s.d.Tasks.Get(s.ctx, id)
	return t.State
}

func (s *system) openQuestion(t *testing.T, taskID int64) tasks.Question {
	t.Helper()
	qs, _ := s.d.Tasks.Questions(s.ctx, taskID)
	for _, q := range qs {
		if q.Open() {
			return q
		}
	}
	t.Fatal("no open question")
	return tasks.Question{}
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
