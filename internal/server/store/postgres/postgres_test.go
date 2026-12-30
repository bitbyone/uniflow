//go:build integration

package postgres_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/app"
	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/core/runs"
	"github.com/bitbyone/uniflow/internal/server/core/threads"
	"github.com/bitbyone/uniflow/internal/server/store/postgres"
	"github.com/bitbyone/uniflow/internal/server/store/sealed"
)

// The domain on real PostgreSQL: what memstore does in the fast tests,
// this store does too.
func TestAThreadLivesThroughItsWholeLifeInPostgres(t *testing.T) {
	ctx := context.Background()
	st := open(t, ctx)
	d := app.NewDomain(st, nop{}, nopGateway{}, nil, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	must(t, d.EnsureDefaults(ctx))
	must(t, st.UpsertPersona(ctx, config.Persona{Name: "reviewer", DisplayName: "Reviewer", Agent: "claude"}))
	p, err := d.Projects.Save(ctx, projects.Project{Name: "demo", Env: "dev", Persona: "engineer", SlackChannel: "C1",
		Repos: []projects.Repo{{URL: "https://example.com/x.git", BaseBranch: "main"}}})
	must(t, err)
	must(t, d.Fleet.Register(ctx, protocol.Register{WorkerID: "w1", Secret: "0123456789abcdef0123456789abcdef"}))
	must(t, d.Fleet.Approve(ctx, "w1"))
	must(t, d.Runs.WorkerHello(ctx, protocol.Hello{WorkerID: "w1", Machine: protocol.Machine{Unibox: "0.30.0",
		Envs: []protocol.Env{{Name: "dev", Kit: "docker.io/bitbyone/uniflow-kit:0.1.0"}}}}))

	thread, err := d.Threads.Open(ctx, threads.NewThread{ProjectID: p.ID, Text: "Do it", By: "jan", SlackChannel: "C1", SlackThreadTS: "1.1"})
	must(t, err)
	ok, err := d.Runs.DispatchOne(ctx)
	must(t, err)
	if !ok {
		t.Fatal("nothing dispatched")
	}
	rs, _ := d.Runs.List(ctx, thread.ID)
	run := rs[0].ID
	must(t, d.Runs.RunStarted(ctx, "w1", protocol.RunStarted{RunID: run, AttachCommand: "unibox resume uf-1-1", Step: protocol.StepSandbox}))
	must(t, d.Runs.RunStep(ctx, "w1", protocol.RunStep{RunID: run, Step: protocol.StepWork}))
	used := protocol.Usage{Turns: 1, ContextStart: 20000, ContextUsed: 25000, ContextSize: 1000000, InputTokens: 4, OutputTokens: 138, Cost: 0.21, Currency: "USD"}
	must(t, d.Runs.RunUsage(ctx, "w1", protocol.RunUsage{RunID: run, Usage: used}))
	call(t, d, run, protocol.ToolAskHuman, `{"question":"Sure?","options":["Yes"]}`)
	qs, _ := d.Threads.Questions(ctx, thread.ID)
	if n, err := d.Runs.Now(ctx); err != nil || len(n.Asks) != 1 || n.Asks[0].Question.ID != qs[0].ID || len(n.Agents) != 0 {
		t.Fatalf("now %+v, %v", n, err)
	}
	must(t, d.Threads.Answer(ctx, qs[0].ID, "Yes", "jan"))
	_, err = d.Threads.Post(ctx, thread.ID, "and add tests", "jan", "1.2", threads.Attachment{Name: "a.log", MIME: "text/plain", Data: []byte("one")}, threads.Attachment{Name: "b.log", MIME: "text/plain", Data: []byte("two!")})
	must(t, err)
	if got := call(t, d, run, protocol.ToolReadMessages, `{}`); got != "jan (human): and add tests [attachment 1: a.log, text/plain, 1 KB] [attachment 2: b.log, text/plain, 1 KB]" {
		t.Fatalf("read_messages %q", got)
	}
	if m, err := d.Threads.MessageBySlack(ctx, "C1", "1.2"); err != nil || m.Text != "and add tests" {
		t.Fatalf("by Slack %+v, %v", m, err)
	}
	if _, err := d.Threads.MessageBySlack(ctx, "C2", "1.2"); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("another channel's: %v", err)
	}
	if a, err := d.Runs.Attachment(ctx, "w1", run, 2); err != nil || a.Name != "b.log" || string(a.Data) != "two!" || a.Size != 4 {
		t.Fatalf("attachment %+v, %v", a, err)
	}
	call(t, d, run, protocol.ToolFinish, `{"summary":"done"}`)

	got, err := d.Threads.BySlack(ctx, "C1", "1.1")
	must(t, err)
	if got.State != threads.StateDone {
		t.Fatalf("thread %+v", got)
	}
	r, _ := d.Runs.Get(ctx, run)
	if r.State != runs.StateFinished || r.AttachCommand != "unibox resume uf-1-1" || r.Usage != used || r.FinishedAt == nil {
		t.Fatalf("run %+v", r)
	}
	if len(r.Steps) != 2 || r.Steps[1].Name != protocol.StepWork || r.Steps[1].At.IsZero() {
		t.Fatalf("steps %+v", r.Steps)
	}
	if rs, err := st.StartedRuns(ctx, "dev", 5); err != nil || len(rs) != 1 {
		t.Fatalf("started %+v, %v", rs, err)
	}
	if n, err := d.Runs.Now(ctx); err != nil || len(n.Asks) != 0 || len(n.Ended) != 1 || n.Ended[0].Text != "done" {
		t.Fatalf("now %+v, %v", n, err)
	}
	if m, err := st.LastMeasured(ctx, r.Agent, r.Model); err != nil || m.ID != run || m.GivenTokens == 0 {
		t.Fatalf("measured %+v, %v", m, err)
	}
	if _, err := st.LastMeasured(ctx, r.Agent, "another"); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("another model's: %v", err)
	}
	if got.Lead != "engineer" {
		t.Fatalf("lead %q", got.Lead)
	}
	note, err := d.Threads.Note(ctx, thread.ID, threads.System(), "reviewer", threads.KindHandoff, "look")
	must(t, err)
	if m, _ := d.Threads.Message(ctx, note.ID); m.To != "reviewer" || m.Kind != threads.KindHandoff {
		t.Fatalf("note %+v", m)
	}
	es, err := d.Threads.Events(ctx, thread.ID, 0)
	must(t, err)
	kinds := map[threads.EventKind]int{}
	for _, e := range es {
		kinds[e.Kind]++
	}
	if kinds[threads.EventTool] != 3 || kinds[threads.EventRunEnded] != 1 || kinds[threads.EventMessage] != 6 || es[len(es)-1].Target != "reviewer" || !strings.Contains(string(es[len(es)-1].Data), `"kind": "handoff"`) {
		t.Fatalf("events %v, last %s", kinds, es[len(es)-1].Data)
	}
	if ms, _ := d.Threads.Messages(ctx, thread.ID, 0); len(ms) != 6 {
		t.Fatalf("%d messages, want 6: %+v", len(ms), ms)
	}
}

func TestATransactionThatFailsLeavesNothingBehind(t *testing.T) {
	ctx := context.Background()
	st := open(t, ctx)
	must(t, st.UpsertPersona(ctx, config.DefaultPersona()))

	err := st.InTx(ctx, func(ctx context.Context) error {
		p := projects.Project{Name: "x", Env: "dev", Persona: "engineer"}
		must(t, st.CreateProject(ctx, &p))
		must(t, st.CreateThread(ctx, &threads.Thread{ProjectID: p.ID, Title: "x", State: threads.StateQueued}))
		return core.ErrConflict
	})

	ts, _ := st.ListThreads(ctx, threads.Filter{})
	ps, _ := st.ListProjects(ctx)
	if err == nil || len(ts) != 0 || len(ps) != 0 {
		t.Fatalf("err=%v threads=%v projects=%v", err, ts, ps)
	}
}

func open(t *testing.T, ctx context.Context) *postgres.Store {
	t.Helper()
	return openWith(t, ctx, postgres.Options{})
}

func openWith(t *testing.T, ctx context.Context, o postgres.Options) *postgres.Store {
	t.Helper()
	if o.Box == nil {
		box, err := sealed.New([]byte(strings.Repeat("k", 32)))
		must(t, err)
		o.Box = box
	}
	c, err := tcpostgres.Run(ctx, "postgres:17-alpine",
		tcpostgres.WithDatabase("uniflow"), tcpostgres.WithUsername("uniflow"), tcpostgres.WithPassword("uniflow"),
		testcontainers.WithWaitStrategy(wait.ForLog("database system is ready to accept connections").WithOccurrence(2).WithStartupTimeout(60*time.Second)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Terminate(context.Background()) })
	url, err := c.ConnectionString(ctx, "sslmode=disable")
	must(t, err)
	st, err := postgres.Open(ctx, url, o)
	must(t, err)
	t.Cleanup(st.Close)
	return st
}

func call(t *testing.T, d *app.Domain, run int64, tool, args string) string {
	t.Helper()
	res, err := d.Runs.ToolCall(context.Background(), "w1", protocol.ToolCall{CallID: tool, RunID: run, Tool: tool, Args: json.RawMessage(args)})
	must(t, err)
	if res == nil {
		return ""
	}
	if res.Error != "" {
		t.Fatalf("%s: %s", tool, res.Error)
	}
	return res.Text
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

type nop struct{}

func (nop) Publish(core.LiveEvent) {}

type nopGateway struct{}

func (nopGateway) StartRun(context.Context, string, protocol.RunSpec) error          { return nil }
func (nopGateway) StopRun(context.Context, string, protocol.StopRun) error           { return nil }
func (nopGateway) ToolResult(context.Context, string, protocol.ToolResult) error     { return nil }
func (nopGateway) Deliver(context.Context, string, protocol.DeliverMessage) error    { return nil }
func (nopGateway) Configure(context.Context, string, protocol.WorkerSettings) error  { return nil }
func (nopGateway) Disconnect(string)                                                 {}
func (nopGateway) KeepToken(context.Context, string, protocol.KeepToken) error       { return nil }
func (nopGateway) DropToken(context.Context, string, protocol.DropToken) error       { return nil }
func (nopGateway) CheckSignIns(context.Context, string, protocol.CheckSignIns) error { return nil }
func (nopGateway) StartSignIn(context.Context, string, protocol.StartSignIn) error   { return nil }
func (nopGateway) SignInInput(context.Context, string, protocol.SignInInput) error   { return nil }
func (nopGateway) StopSignIn(context.Context, string, protocol.StopSignIn) error     { return nil }
