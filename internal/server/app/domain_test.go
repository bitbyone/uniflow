package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/app"
	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/fleet"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/core/threads"
	"github.com/bitbyone/uniflow/internal/server/store/memstore"
)

// The domain's behaviour as the person and the workers see it, on the
// in-memory store with a fake gateway to the workers.

func TestNewThreadStartsAnAgentOnAFreeWorker(t *testing.T) {
	f := newFixture(t)
	f.worker("w1", 1)

	thread := f.open("Add a health endpoint")

	start := f.gw.lastStart(t)
	if start.ThreadID != thread.ID || start.Agent != "claude" || start.Env != "dev" {
		t.Fatalf("started %+v", start)
	}
	for _, want := range []string{"Add a health endpoint", start.JobToken} {
		if !strings.Contains(start.Prompt, want) {
			t.Errorf("prompt lacks %q:\n%s", want, start.Prompt)
		}
	}
	if b := start.Repos[0].Branch; !b.Create || b.From != "main" {
		t.Errorf("first run should create the thread branch from main, got %+v", b)
	}
	f.expectState(thread.ID, threads.StateQueued)

	f.started(start.RunID)
	f.expectState(thread.ID, threads.StateRunning)
}

func TestARunKeepsWhatItsAgentReportsItUsed(t *testing.T) {
	f := newFixture(t)
	f.worker("w1", 1)
	thread := f.open("Add a health endpoint")
	run := f.gw.lastStart(t).RunID
	f.started(run)
	used := protocol.Usage{Turns: 2, ContextUsed: 25000, ContextSize: 1000000, InputTokens: 200, OutputTokens: 20, Cost: 0.25, Currency: "USD"}

	f.must(f.d.Runs.RunUsage(f.ctx, "w1", protocol.RunUsage{RunID: run, Usage: used}))

	rs, err := f.d.Runs.List(f.ctx, thread.ID)
	f.must(err)
	if rs[0].Usage != used {
		t.Errorf("usage %+v, want %+v", rs[0].Usage, used)
	}
	if err := f.d.Runs.RunUsage(f.ctx, "w2", protocol.RunUsage{RunID: run, Usage: used}); err == nil {
		t.Error("another worker reported the run's usage")
	}
}

func TestThreadWaitsWhileNoWorkerHasASlot(t *testing.T) {
	f := newFixture(t)
	f.worker("w1", 1)
	first := f.open("first")
	second := f.open("second")

	if n := len(f.gw.starts); n != 1 {
		t.Fatalf("%d runs started, want 1 (one slot)", n)
	}
	f.call(f.gw.lastStart(t).RunID, protocol.ToolFinish, protocol.FinishArgs{Summary: "done"})
	f.dispatch()

	if got := f.gw.lastStart(t).ThreadID; got != second.ID {
		t.Fatalf("next run is for thread %d, want %d", got, second.ID)
	}
	f.expectState(first.ID, threads.StateDone)
}

func TestAskHumanWaitsForTheAnswer(t *testing.T) {
	f := newFixture(t)
	f.worker("w1", 1)
	thread := f.open("Pick a database")
	run := f.gw.lastStart(t).RunID
	f.started(run)

	res := f.call(run, protocol.ToolAskHuman, protocol.AskHumanArgs{Question: "Postgres or SQLite?", Options: []string{"Postgres", "SQLite"}})
	if res != nil {
		t.Fatalf("ask_human answered at once: %+v", res)
	}
	f.expectState(thread.ID, threads.StateWaitingHuman)

	q := f.openQuestion(thread.ID)
	if err := f.d.Threads.Answer(f.ctx, q.ID, "Postgres", "jan"); err != nil {
		t.Fatal(err)
	}

	got := f.gw.lastResult(t)
	if got.CallID != "call-1" || !strings.Contains(got.Text, "Postgres") {
		t.Fatalf("tool result %+v", got)
	}
	f.expectState(thread.ID, threads.StateRunning)
}

func TestAQuestionKeepsItsOptionsAndChoicesInOrder(t *testing.T) {
	f := newFixture(t)
	f.worker("w1", 1)
	thread := f.open("Pick a database")
	run := f.gw.lastStart(t).RunID
	f.started(run)

	f.call(run, protocol.ToolAskHuman, protocol.AskHumanArgs{Question: "Which?", Options: []string{"Either", " "},
		Choices: []protocol.Choice{{Label: "Postgres", Detail: " Durable \n"}, {Label: ""}}})

	want := []threads.Option{{Label: "Either"}, {Label: "Postgres", Detail: "Durable"}}
	if q := f.openQuestion(thread.ID); !reflect.DeepEqual(q.Options, want) {
		t.Fatalf("options %+v", q.Options)
	}
}

func TestAReplyInTheThreadAnswersTheOpenQuestion(t *testing.T) {
	f := newFixture(t)
	f.worker("w1", 1)
	thread := f.open("Pick a database")
	run := f.gw.lastStart(t).RunID
	f.started(run)
	f.call(run, protocol.ToolAskHuman, protocol.AskHumanArgs{Question: "Which one?"})

	if _, err := f.d.Threads.Post(f.ctx, thread.ID, "SQLite, it is a toy", "jan", ""); err != nil {
		t.Fatal(err)
	}

	if got := f.gw.lastResult(t).Text; !strings.Contains(got, "SQLite, it is a toy") {
		t.Fatalf("tool result %q", got)
	}
	if len(f.gw.delivers) != 0 {
		t.Fatalf("an answer is not also delivered as a message: %+v", f.gw.delivers)
	}
}

func TestMessagesReachTheWorkingAgent(t *testing.T) {
	f := newFixture(t)
	f.worker("w1", 1)
	thread := f.open("Refactor the parser")
	run := f.gw.lastStart(t).RunID
	f.started(run)

	if _, err := f.d.Threads.Post(f.ctx, thread.ID, "Keep the public API as it is", "jan", ""); err != nil {
		t.Fatal(err)
	}

	if d := f.gw.delivers; len(d) != 1 || d[0].RunID != run || d[0].Unread != 1 {
		t.Fatalf("delivered %+v", d)
	}
	if got := f.call(run, protocol.ToolReadMessages, protocol.ReadMessagesArgs{}).Text; !strings.Contains(got, "Keep the public API") {
		t.Fatalf("read_messages: %q", got)
	}
	if got := f.call(run, protocol.ToolReadMessages, protocol.ReadMessagesArgs{}).Text; got != "No new messages." {
		t.Fatalf("second read_messages: %q", got)
	}
}

func TestFinishEndsTheThreadAndStopsTheSession(t *testing.T) {
	f := newFixture(t)
	f.worker("w1", 1)
	thread := f.open("Fix the typo")
	run := f.gw.lastStart(t).RunID
	f.started(run)

	f.call(run, protocol.ToolFinish, protocol.FinishArgs{Summary: "Fixed in PR #1"})

	f.expectState(thread.ID, threads.StateDone)
	if s := f.gw.stops; len(s) != 1 || s[0].RunID != run {
		t.Fatalf("stops %+v", s)
	}
	if last := f.messages(thread.ID); last[len(last)-1].Text != "Fixed in PR #1" {
		t.Fatalf("last message %+v", last[len(last)-1])
	}
	// The session ending afterwards changes nothing.
	f.must(f.d.Runs.RunFinished(f.ctx, "w1", protocol.RunFinished{RunID: run, Outcome: protocol.OutcomeStopped}))
	f.expectState(thread.ID, threads.StateDone)
}

func TestAnAgentLearnsOfAMessageWithinItsTurn(t *testing.T) {
	f := newFixture(t)
	f.worker("w1", 1)
	thread := f.open("Add hello.sh")
	run := f.gw.lastStart(t).RunID
	f.started(run)
	if _, err := f.d.Threads.Post(f.ctx, thread.ID, "Print the date too", "jan", ""); err != nil {
		t.Fatal(err)
	}

	if got := f.call(run, protocol.ToolUpdateStatus, protocol.UpdateStatusArgs{Text: "writing it"}).Text; !strings.Contains(got, "call read_messages") {
		t.Fatalf("update_status: %q", got)
	}
	res, err := f.d.Runs.ToolCall(f.ctx, "w1", protocol.ToolCall{CallID: "early", RunID: run, Tool: protocol.ToolFinish, Args: json.RawMessage(`{"summary":"done"}`)})
	f.must(err)
	if !strings.Contains(res.Error, "read_messages") {
		t.Fatalf("finish with a message unread: %+v", res)
	}
	f.expectState(thread.ID, threads.StateRunning)

	f.call(run, protocol.ToolReadMessages, protocol.ReadMessagesArgs{})
	if got := f.call(run, protocol.ToolUpdateStatus, protocol.UpdateStatusArgs{Text: "adding the date"}).Text; got != "Status updated." {
		t.Fatalf("update_status once read: %q", got)
	}
	f.call(run, protocol.ToolFinish, protocol.FinishArgs{Summary: "done"})
	f.expectState(thread.ID, threads.StateDone)
}

func TestAMessageReopensAFinishedThreadOnItsBranch(t *testing.T) {
	f := newFixture(t)
	f.worker("w1", 1)
	thread := f.open("Fix the typo")
	run := f.gw.lastStart(t).RunID
	f.started(run)
	f.call(run, protocol.ToolFinish, protocol.FinishArgs{Summary: "done"})

	if _, err := f.d.Threads.Post(f.ctx, thread.ID, "One more typo in the README", "jan", ""); err != nil {
		t.Fatal(err)
	}
	f.dispatch()

	again := f.gw.lastStart(t)
	if again.RunID == run || again.ThreadID != thread.ID {
		t.Fatalf("restarted %+v", again)
	}
	if b := again.Repos[0].Branch; b.Create || b.Base != "main" {
		t.Errorf("a later run takes the existing branch, or makes it from main if none was pushed; got %+v", b)
	}
	if !strings.Contains(again.Prompt, "One more typo") || !strings.Contains(again.Prompt, "Fix the typo") {
		t.Errorf("prompt lacks the thread:\n%s", again.Prompt)
	}
}

func TestClosingAThreadStopsItsAgent(t *testing.T) {
	f := newFixture(t)
	f.worker("w1", 1)
	thread := f.open("Explore")
	run := f.gw.lastStart(t).RunID
	f.started(run)

	f.must(f.d.Threads.Close(f.ctx, thread.ID, "jan"))

	f.expectState(thread.ID, threads.StateDone)
	if s := f.gw.stops; len(s) != 1 || s[0].RunID != run {
		t.Fatalf("stops %+v", s)
	}
}

func TestASessionEndingWithoutFinishFailsTheThread(t *testing.T) {
	f := newFixture(t)
	f.worker("w1", 1)
	thread := f.open("Explore")
	run := f.gw.lastStart(t).RunID
	f.started(run)

	f.must(f.d.Runs.RunFinished(f.ctx, "w1", protocol.RunFinished{RunID: run, Outcome: protocol.OutcomeFailed, Error: "exit 1"}))

	f.expectState(thread.ID, threads.StateFailed)
}

func TestADiagramThatFailsToRenderIsPostedAsSource(t *testing.T) {
	f := newFixture(t)
	f.render.err = errors.New("kroki down")
	f.worker("w1", 1)
	thread := f.open("Draw it")
	run := f.gw.lastStart(t).RunID
	f.started(run)

	res := f.call(run, protocol.ToolRenderDiagram, protocol.RenderDiagramArgs{Mermaid: "graph TD; A-->B", Title: "Flow"})

	if !strings.Contains(res.Text, "kroki down") {
		t.Fatalf("result %q", res.Text)
	}
	if last := f.messages(thread.ID); !strings.Contains(last[len(last)-1].Text, "A-->B") {
		t.Fatalf("last message %+v", last[len(last)-1])
	}
}

func TestADiagramIsToldToSlack(t *testing.T) {
	f := newFixture(t)
	f.worker("w1", 1)
	thread := f.open("Draw it")
	run := f.gw.lastStart(t).RunID
	f.started(run)

	f.call(run, protocol.ToolRenderDiagram, protocol.RenderDiagramArgs{Mermaid: "graph TD; A-->B", Title: "Flow"})

	all := f.messages(thread.ID)
	if want := (core.LiveEvent{Kind: core.LiveMessageCreated, ThreadID: thread.ID, ID: all[len(all)-1].ID}); !slices.Contains(f.live.events, want) {
		t.Fatalf("%+v is not among %+v", want, f.live.events)
	}
}

func TestAPictureIsPostedAndKeptOnce(t *testing.T) {
	f := newFixture(t)
	f.worker("w1", 1)
	thread := f.open("Show it")
	run := f.gw.lastStart(t).RunID
	f.started(run)
	png := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 300)...)

	f.call(run, protocol.ToolPostImage, protocol.PostedImage{Path: "/work/shot.jpg", Caption: "The new page", Data: png})

	all := f.messages(thread.ID)
	last := all[len(all)-1]
	if last.Text != "The new page" || len(last.Attachments) != 1 || last.Attachments[0].Size != len(png) {
		t.Fatalf("last message %+v", last)
	}
	if !slices.Contains(f.live.events, core.LiveEvent{Kind: core.LiveMessageCreated, ThreadID: thread.ID, ID: last.ID}) {
		t.Fatal("no one is told of it, so Slack never gets it")
	}
	att, err := f.d.Threads.Attachment(f.ctx, last.Attachments[0].ID)
	if err != nil || att.Name != "shot.png" || att.MIME != "image/png" || !bytes.Equal(att.Data, png) {
		t.Fatalf("attachment %s %s, %d bytes, %v", att.Name, att.MIME, len(att.Data), err)
	}
	events, err := f.d.Threads.Events(f.ctx, thread.ID, 0)
	f.must(err)
	kept, _ := json.Marshal(events)
	if s := string(kept); strings.Contains(s, "iVBORw0K") || !strings.Contains(s, `"bytes":308`) {
		t.Fatalf("the steps keep the picture: %s", s)
	}
}

func TestAnAgentOpensWhatThePersonSent(t *testing.T) {
	f := newFixture(t)
	f.worker("w1", 1)
	shot := threads.Attachment{Name: "page.png", MIME: "image/png", Data: make([]byte, 1500)}
	thread, err := f.d.Threads.Open(f.ctx, threads.NewThread{ProjectID: f.project.ID, Text: "Fix this", By: "jan", Files: []threads.Attachment{shot}})
	f.must(err)
	f.dispatch()
	start := f.gw.lastStart(t)
	id := f.messages(thread.ID)[0].Attachments[0].ID
	if want := fmt.Sprintf("Fix this [attachment %d: page.png, image/png, 2 KB]", id); !strings.Contains(start.Prompt, want) {
		t.Fatalf("the prompt lacks %q:\n%s", want, start.Prompt)
	}
	f.started(start.RunID)

	got, err := f.d.Runs.Attachment(f.ctx, "w1", start.RunID, id)
	if err != nil || len(got.Data) != 1500 {
		t.Fatalf("%d bytes, %v", len(got.Data), err)
	}
	if said := f.call(start.RunID, protocol.ToolOpenFile, protocol.OpenedFile{Attachment: id, Path: "/work/a/page.png"}).Text; !strings.Contains(said, "page.png (image/png) is at /work/a/page.png") {
		t.Fatalf("told %q", said)
	}

	_, err = f.d.Threads.Post(f.ctx, thread.ID, "", "jan", "", threads.Attachment{Name: "a.log", MIME: "text/plain", Data: []byte("x")}, shot)
	f.must(err)
	if said := f.call(start.RunID, protocol.ToolReadMessages, map[string]any{}).Text; !strings.Contains(said, "a.log, page.png [attachment ") || strings.Count(said, "[attachment ") != 2 {
		t.Fatalf("read %q", said)
	}
}

func TestAnAnswerMayComeWithAFile(t *testing.T) {
	f := newFixture(t)
	f.worker("w1", 1)
	thread := f.open("Draw it")
	run := f.gw.lastStart(t).RunID
	f.started(run)
	_, err := f.d.Runs.ToolCall(f.ctx, "w1", protocol.ToolCall{CallID: "q", RunID: run, Tool: protocol.ToolAskHuman, Args: json.RawMessage(`{"question":"Like what?"}`)})
	f.must(err)

	_, err = f.d.Threads.Post(f.ctx, thread.ID, "Like this", "jan", "", threads.Attachment{Name: "sketch.png", MIME: "image/png", Data: []byte("x")})
	f.must(err)

	if got := f.gw.results[len(f.gw.results)-1].Text; !strings.Contains(got, "The person answered: Like this [attachment ") {
		t.Fatalf("the agent is told %q", got)
	}
}

func TestAnAttachmentOfAnotherThreadIsNotGiven(t *testing.T) {
	f := newFixture(t)
	f.worker("w1", 2)
	other, err := f.d.Threads.Open(f.ctx, threads.NewThread{ProjectID: f.project.ID, Text: "Mine", By: "jan", Files: []threads.Attachment{{Name: "a.txt", MIME: "text/plain", Data: []byte("x")}}})
	f.must(err)
	f.dispatch()
	f.open("Theirs")
	run := f.gw.lastStart(t).RunID
	f.started(run)

	if _, err := f.d.Runs.Attachment(f.ctx, "w1", run, f.messages(other.ID)[0].Attachments[0].ID); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("got it: %v", err)
	}
}

func TestWhatIsNoPictureIsNotPosted(t *testing.T) {
	f := newFixture(t)
	f.worker("w1", 1)
	f.open("Show it")
	run := f.gw.lastStart(t).RunID
	f.started(run)
	args, _ := json.Marshal(protocol.PostedImage{Path: "/work/a.png", Data: []byte("<html>")})

	res, err := f.d.Runs.ToolCall(f.ctx, "w1", protocol.ToolCall{CallID: "x", RunID: run, Tool: protocol.ToolPostImage, Args: args})

	if err != nil || !strings.Contains(res.Error, "no PNG") {
		t.Fatalf("%+v, %v", res, err)
	}
}

func TestToolCallsOfARunNotOnTheWorkerAreRefused(t *testing.T) {
	f := newFixture(t)
	f.worker("w1", 1)
	f.open("Explore")
	run := f.gw.lastStart(t).RunID

	_, err := f.d.Runs.ToolCall(f.ctx, "w2", protocol.ToolCall{CallID: "x", RunID: run, Tool: protocol.ToolUpdateStatus, Args: json.RawMessage(`{}`)})

	if !errors.Is(err, core.ErrConflict) {
		t.Fatalf("err = %v, want conflict", err)
	}
}

// fixture

type fixture struct {
	t       *testing.T
	ctx     context.Context
	d       *app.Domain
	gw      *fakeGateway
	render  *fakeRenderer
	live    livePublisher
	repos   *fakeRepositories
	mcp     *fakeMCP
	project projects.Project
	calls   int
}

func newFixture(t *testing.T) *fixture {
	f := &fixture{t: t, ctx: context.Background(), gw: &fakeGateway{}, render: &fakeRenderer{}, repos: &fakeRepositories{}, mcp: &fakeMCP{}}
	st := memstore.New()
	f.d = app.NewDomain(st, &f.live, f.gw, f.render, f.repos, f.mcp, slog.New(slog.NewTextHandler(io.Discard, nil)))
	f.must(f.d.EnsureDefaults(f.ctx))
	p, err := f.d.Projects.Save(f.ctx, projects.Project{
		Name: "demo", Env: "dev", Persona: config.DefaultPersona().Name,
		Repos: []projects.Repo{{URL: "https://github.com/example/demo.git", BaseBranch: "main"}},
	})
	f.must(err)
	f.project = p
	return f
}

func (f *fixture) must(err error) {
	f.t.Helper()
	if err != nil {
		f.t.Fatal(err)
	}
}

// worker registers, approves, configures and connects a worker.
func (f *fixture) worker(id string, slots int) {
	f.t.Helper()
	f.must(f.d.Fleet.Register(f.ctx, protocol.Register{WorkerID: id, Secret: secret}))
	f.must(f.d.Fleet.Approve(f.ctx, id))
	set := fleet.DefaultSettings()
	set.Slots = slots
	f.must(f.d.Fleet.Configure(f.ctx, id, set))
	f.must(f.d.Runs.WorkerHello(f.ctx, hello(id)))
}

const secret = "0123456789abcdef0123456789abcdef"

// hello is a worker connecting from a machine that has the fixture's env
// with uniflow's kit.
func hello(id string) protocol.Hello {
	return protocol.Hello{WorkerID: id, Machine: protocol.Machine{Unibox: "0.30.0",
		Envs: []protocol.Env{{Name: "dev", Kit: "docker.io/bitbyone/uniflow-kit:0.1.0"}}}}
}

// open starts a thread and dispatches, as the server's loop would.
func (f *fixture) open(text string) threads.Thread {
	f.t.Helper()
	thread, err := f.d.Threads.Open(f.ctx, threads.NewThread{ProjectID: f.project.ID, Text: text, By: "jan"})
	f.must(err)
	f.dispatch()
	return thread
}

func (f *fixture) dispatch() {
	f.t.Helper()
	for {
		ok, err := f.d.Runs.DispatchOne(f.ctx)
		f.must(err)
		if !ok {
			return
		}
	}
}

func (f *fixture) started(runID int64) {
	f.t.Helper()
	f.must(f.d.Runs.RunStarted(f.ctx, "w1", protocol.RunStarted{RunID: runID}))
}

func (f *fixture) call(runID int64, tool string, args any) *protocol.ToolResult {
	f.t.Helper()
	raw, _ := json.Marshal(args)
	f.calls++
	res, err := f.d.Runs.ToolCall(f.ctx, "w1", protocol.ToolCall{CallID: "call-" + string(rune('0'+f.calls)), RunID: runID, Tool: tool, Args: raw})
	f.must(err)
	if res != nil && res.Error != "" {
		f.t.Fatalf("%s: %s", tool, res.Error)
	}
	return res
}

func (f *fixture) expectState(threadID int64, want threads.State) {
	f.t.Helper()
	got, err := f.d.Threads.Get(f.ctx, threadID)
	f.must(err)
	if got.State != want {
		f.t.Fatalf("thread %d is %s, want %s", threadID, got.State, want)
	}
}

func (f *fixture) openQuestion(threadID int64) threads.Question {
	f.t.Helper()
	qs, err := f.d.Threads.Questions(f.ctx, threadID)
	f.must(err)
	for _, q := range qs {
		if q.Open() {
			return q
		}
	}
	f.t.Fatal("no open question")
	return threads.Question{}
}

func (f *fixture) messages(threadID int64) []threads.Message {
	f.t.Helper()
	ms, err := f.d.Threads.Messages(f.ctx, threadID, 0)
	f.must(err)
	return ms
}

// livePublisher keeps what is told to the web UI and Slack.
type livePublisher struct{ events []core.LiveEvent }

func (p *livePublisher) Publish(e core.LiveEvent) { p.events = append(p.events, e) }

type fakeGateway struct {
	mu         sync.Mutex
	configured map[string]protocol.WorkerSettings
	starts     []protocol.RunSpec
	stops      []protocol.StopRun
	results    []protocol.ToolResult
	delivers   []protocol.DeliverMessage
	keeps      []protocol.KeepToken
	keptBy     []string
	drops      []protocol.DropToken
	signIns    []protocol.StartSignIn
	inputs     []protocol.SignInInput
}

func (g *fakeGateway) StartRun(_ context.Context, _ string, s protocol.RunSpec) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.starts = append(g.starts, s)
	return nil
}

func (g *fakeGateway) StopRun(_ context.Context, _ string, s protocol.StopRun) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.stops = append(g.stops, s)
	return nil
}

func (g *fakeGateway) ToolResult(_ context.Context, _ string, r protocol.ToolResult) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.results = append(g.results, r)
	return nil
}

func (g *fakeGateway) Deliver(_ context.Context, _ string, d protocol.DeliverMessage) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.delivers = append(g.delivers, d)
	return nil
}

func (g *fakeGateway) Configure(_ context.Context, id string, s protocol.WorkerSettings) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.configured == nil {
		g.configured = map[string]protocol.WorkerSettings{}
	}
	g.configured[id] = s
	return nil
}

func (g *fakeGateway) Disconnect(string) {}

func (g *fakeGateway) KeepToken(_ context.Context, id string, t protocol.KeepToken) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.keeps, g.keptBy = append(g.keeps, t), append(g.keptBy, id)
	return nil
}

func (g *fakeGateway) DropToken(_ context.Context, _ string, t protocol.DropToken) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.drops = append(g.drops, t)
	return nil
}

func (g *fakeGateway) CheckSignIns(context.Context, string, protocol.CheckSignIns) error { return nil }

func (g *fakeGateway) StartSignIn(_ context.Context, _ string, s protocol.StartSignIn) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.signIns = append(g.signIns, s)
	return nil
}

func (g *fakeGateway) SignInInput(_ context.Context, _ string, in protocol.SignInInput) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.inputs = append(g.inputs, in)
	return nil
}

func (g *fakeGateway) StopSignIn(context.Context, string, protocol.StopSignIn) error { return nil }

func (g *fakeGateway) lastStart(t *testing.T) protocol.RunSpec {
	t.Helper()
	if len(g.starts) == 0 {
		t.Fatal("no run started")
	}
	return g.starts[len(g.starts)-1]
}

func (g *fakeGateway) lastResult(t *testing.T) protocol.ToolResult {
	t.Helper()
	if len(g.results) == 0 {
		t.Fatal("no tool result sent")
	}
	return g.results[len(g.results)-1]
}

type fakeRenderer struct{ err error }

func (r *fakeRenderer) RenderMermaid(context.Context, string) ([]byte, error) {
	return []byte("png"), r.err
}
