package slack_test

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	goslack "github.com/slack-go/slack"
	"github.com/slack-go/slack/socketmode"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/app"
	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
	"github.com/bitbyone/uniflow/internal/server/core/tasks"
	"github.com/bitbyone/uniflow/internal/server/slack"
	"github.com/bitbyone/uniflow/internal/server/store/memstore"
)

func TestATopLevelMessageInAProjectChannelOpensATask(t *testing.T) {
	f := newFixture(t)

	f.must(f.slack.HandleMessage(f.ctx, slack.Incoming{Channel: "C1", User: "U1", Text: "Add dark mode", TS: "100.1"}))

	got, err := f.d.Tasks.BySlackThread(f.ctx, "C1", "100.1")
	f.must(err)
	if got.Title != "Add dark mode" || got.CreatedBy != "Jan" {
		t.Fatalf("task %+v", got)
	}
}

func TestMessagesInOtherChannelsAreIgnored(t *testing.T) {
	f := newFixture(t)

	f.must(f.slack.HandleMessage(f.ctx, slack.Incoming{Channel: "C-random", User: "U1", Text: "lunch?", TS: "1.1"}))

	ts, err := f.d.Tasks.List(f.ctx, tasks.Filter{})
	f.must(err)
	if len(ts) != 0 {
		t.Fatalf("tasks %+v", ts)
	}
}

func TestAnAgentsQuestionIsPostedInTheThreadAsThePersonaWithButtons(t *testing.T) {
	f := newFixture(t)
	f.must(f.slack.HandleMessage(f.ctx, slack.Incoming{Channel: "C1", User: "U1", Text: "Pick a DB", TS: "100.1"}))
	task, _ := f.d.Tasks.BySlackThread(f.ctx, "C1", "100.1")
	run := f.startRun(task.ID)

	_, err := f.d.Runs.ToolCall(f.ctx, "w1", protocol.ToolCall{CallID: "c1", RunID: run, Tool: protocol.ToolAskHuman,
		Args: json.RawMessage(`{"question":"Postgres or SQLite?","options":["Postgres","SQLite"]}`)})
	f.must(err)
	f.syncAll(task.ID)

	post := f.api.find(t, "Postgres or SQLite?")
	if post.Get("thread_ts") != "100.1" || post.Get("username") != "Engineer" || !strings.Contains(post.Get("blocks"), `"value":"`) {
		t.Fatalf("post %v", post)
	}
	// Slack refuses a message whose buttons share an action ID.
	if b := post.Get("blocks"); !strings.Contains(b, `"action_id":"uniflow_answer_0"`) || !strings.Contains(b, `"action_id":"uniflow_answer_1"`) {
		t.Fatalf("buttons %s", b)
	}
}

func TestChoicesThatSayMoreAreListedAboveTheirButtons(t *testing.T) {
	f := newFixture(t)
	f.must(f.slack.HandleMessage(f.ctx, slack.Incoming{Channel: "C1", User: "U1", Text: "Pick a DB", TS: "100.1"}))
	task, _ := f.d.Tasks.BySlackThread(f.ctx, "C1", "100.1")
	run := f.startRun(task.ID)
	_, err := f.d.Runs.ToolCall(f.ctx, "w1", protocol.ToolCall{CallID: "c1", RunID: run, Tool: protocol.ToolAskHuman,
		Args: json.RawMessage(`{"question":"Which store?","choices":[
			{"label":"Postgres","detail":"**Durable**, see [docs](https://postgresql.org)"},
			{"label":"SQLite","detail":"One file, no server"}]}`)})
	f.must(err)
	f.syncAll(task.ID)

	b := f.api.find(t, "Which store?").Get("blocks")
	for _, want := range []string{
		"\"text\":\"• *Postgres* — *Durable*, see \\u003chttps://postgresql.org|docs\\u003e\\n• *SQLite* — One file, no server\"",
		`"text":"SQLite","emoji":false},"action_id":"uniflow_answer_1"`,
		`|SQLite"`,
	} {
		if !strings.Contains(b, want) {
			t.Fatalf("blocks lack %s:\n%s", want, b)
		}
	}
}

func TestClickingAnOptionAnswersTheQuestion(t *testing.T) {
	f := newFixture(t)
	f.must(f.slack.HandleMessage(f.ctx, slack.Incoming{Channel: "C1", User: "U1", Text: "Pick a DB", TS: "100.1"}))
	task, _ := f.d.Tasks.BySlackThread(f.ctx, "C1", "100.1")
	run := f.startRun(task.ID)
	_, err := f.d.Runs.ToolCall(f.ctx, "w1", protocol.ToolCall{CallID: "c1", RunID: run, Tool: protocol.ToolAskHuman,
		Args: json.RawMessage(`{"question":"Which?","options":["Postgres"]}`)})
	f.must(err)
	qs, _ := f.d.Tasks.Questions(f.ctx, task.ID)

	f.must(f.slack.HandleAction(f.ctx, "uniflow_answer_0", fmt.Sprintf("%d|Postgres", qs[0].ID), "U1"))

	qs, _ = f.d.Tasks.Questions(f.ctx, task.ID)
	if qs[0].Answer != "Postgres" || qs[0].AnsweredBy != "Jan" {
		t.Fatalf("question %+v", qs[0])
	}
}

func TestAThreadReplyGoesToTheTaskAndIsNotEchoed(t *testing.T) {
	f := newFixture(t)
	f.must(f.slack.HandleMessage(f.ctx, slack.Incoming{Channel: "C1", User: "U1", Text: "Pick a DB", TS: "100.1"}))
	task, _ := f.d.Tasks.BySlackThread(f.ctx, "C1", "100.1")

	f.must(f.slack.HandleMessage(f.ctx, slack.Incoming{Channel: "C1", User: "U1", Text: "SQLite please", TS: "100.2", ThreadTS: "100.1"}))
	f.syncAll(task.ID)

	ms, _ := f.d.Tasks.Messages(f.ctx, task.ID, 0)
	if last := ms[len(ms)-1]; last.Text != "SQLite please" {
		t.Fatalf("last message %+v", last)
	}
	for _, p := range f.api.posts {
		if strings.Contains(p.Get("text"), "SQLite please") {
			t.Fatalf("echoed back to Slack: %v", p)
		}
	}
}

func TestAPictureIsPostedInTheThreadWithWhoseItIs(t *testing.T) {
	f := newFixture(t)
	f.must(f.slack.HandleMessage(f.ctx, slack.Incoming{Channel: "C1", User: "U1", Text: "Show me", TS: "100.1"}))
	task, _ := f.d.Tasks.BySlackThread(f.ctx, "C1", "100.1")
	from := tasks.Author{Kind: tasks.AuthorAgent, Name: "engineer", DisplayName: "Engineer"}
	_, err := f.d.Tasks.Say(f.ctx, task.ID, from, "The new page", &tasks.Attachment{Name: "shot.png", MIME: "image/png", Data: []byte("png")})
	f.must(err)

	f.syncAll(task.ID)

	if len(f.api.files) != 1 {
		t.Fatalf("%d files", len(f.api.files))
	}
	got := f.api.files[0]
	if got.Get("channel_id") != "C1" || got.Get("thread_ts") != "100.1" || got.Get("initial_comment") != "*Engineer:* The new page" {
		t.Fatalf("posted %v", got)
	}
}

func TestTheStatusIsOneMessageEditedInPlace(t *testing.T) {
	f := newFixture(t)
	f.must(f.slack.HandleMessage(f.ctx, slack.Incoming{Channel: "C1", User: "U1", Text: "Go", TS: "100.1"}))
	task, _ := f.d.Tasks.BySlackThread(f.ctx, "C1", "100.1")
	run := f.startRun(task.ID)

	for _, s := range []string{"Reading", "Testing"} {
		_, err := f.d.Runs.ToolCall(f.ctx, "w1", protocol.ToolCall{CallID: s, RunID: run, Tool: protocol.ToolUpdateStatus,
			Args: json.RawMessage(`{"text":"` + s + `"}`)})
		f.must(err)
		f.must(f.slack.Sync(f.ctx, core.LiveEvent{Kind: core.LiveTaskUpdated, TaskID: task.ID}))
	}

	statusPosts := 0
	for _, p := range f.api.posts {
		if strings.Contains(p.Get("text"), "working") {
			statusPosts++
		}
	}
	if statusPosts != 1 || len(f.api.updates) != 1 || !strings.Contains(f.api.updates[0].Get("text"), "Testing") {
		t.Fatalf("status posts %d, updates %v", statusPosts, f.api.updates)
	}
}

// fixture

type fixture struct {
	t     *testing.T
	ctx   context.Context
	d     *app.Domain
	api   *fakeSlack
	slack *slack.Adapter
	// The public address of the settings.
	public string
}

func newFixture(t *testing.T) *fixture {
	f := &fixture{t: t, ctx: context.Background(), api: newFakeSlack(t)}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	st := memstore.New()
	f.d = app.NewDomain(st, nop{}, nopGateway{}, nil, nil, nil, log)
	f.must(f.d.EnsureDefaults(f.ctx))
	_, err := f.d.Projects.Save(f.ctx, projects.Project{Name: "web", SlackChannel: "C1", Env: "dev", Persona: "engineer"})
	f.must(err)
	f.slack = slack.New(slack.Deps{
		API: f.api.client("xoxb-test"), Tasks: f.d.Tasks, Projects: f.d.Projects, Personas: f.d.Config, Guard: f.d.Runs,
		Manager: slack.Manager{Token: "xoxp-test", URL: f.api.srv.URL + "/"},
		Dial:    func(_, bot string) (slack.API, *socketmode.Client) { return f.api.client(bot), nil },
		Public:  func() string { return f.public }, Log: log,
	})
	f.d.Config.SetSlackApps(f.slack)
	return f
}

func (f *fixture) must(err error) {
	f.t.Helper()
	if err != nil {
		f.t.Fatal(err)
	}
}

// startRun puts the task's queued run on worker w1 and starts it.
func (f *fixture) startRun(taskID int64) int64 {
	f.t.Helper()
	f.must(f.d.Fleet.Register(f.ctx, protocol.Register{WorkerID: "w1", Secret: "0123456789abcdef0123456789abcdef"}))
	f.must(f.d.Fleet.Approve(f.ctx, "w1"))
	f.must(f.d.Runs.WorkerHello(f.ctx, protocol.Hello{WorkerID: "w1", Machine: protocol.Machine{Unibox: "0.30.0",
		Envs: []protocol.Env{{Name: "dev", Kit: "docker.io/bitbyone/uniflow-kit:0.1.0"}}}}))
	ok, err := f.d.Runs.DispatchOne(f.ctx)
	f.must(err)
	if !ok {
		f.t.Fatal("nothing dispatched")
	}
	active, _ := f.d.Runs.List(f.ctx, taskID)
	run := active[len(active)-1].ID
	f.must(f.d.Runs.RunStarted(f.ctx, "w1", protocol.RunStarted{RunID: run}))
	return run
}

// syncAll replays the events the bus would carry for a task's messages.
func (f *fixture) syncAll(taskID int64) {
	ms, err := f.d.Tasks.Messages(f.ctx, taskID, 0)
	f.must(err)
	for _, m := range ms {
		f.must(f.slack.Sync(f.ctx, core.LiveEvent{Kind: core.LiveMessageCreated, TaskID: taskID, ID: m.ID}))
	}
}

// fakeSlack is Slack's Web API as far as uniflow uses it; the real client
// talks to it, so what is recorded is what Slack would receive.
type fakeSlack struct {
	srv            *httptest.Server
	posts, updates []url.Values
	files          []url.Values
	whispers       []url.Values
	joined         []string // channels the app joined
	noJoin         bool     // the app may not join
	infos          int      // how often a channel was asked about
	// What the manager did, the invitations, and a bot that was put out.
	did, invited []string
	noInstall    string // why an app is not installed
	mute         string
	noFiles      bool     // the app has no files:read
	thread       []string // files of the thread it reads
}

// sent are the files people sent, by name.
var sent = map[string]string{"page.png": png, "photo.HEIC": "heic", "photo-small": "\xff\xd8\xffjpeg", "a.log": "it broke"}

const png = "\x89PNG\r\n\x1a\npicture"

func (f *fakeSlack) file(name, mime string) goslack.File {
	return goslack.File{ID: "F-" + name, Name: name, Mimetype: mime, Size: len(sent[name]), URLPrivateDownload: f.srv.URL + "/files-pri/" + name}
}

func (f *fakeSlack) inThread() string {
	files := []goslack.File{}
	for _, n := range f.thread {
		files = append(files, f.file(n, "image/png"))
	}
	b, _ := json.Marshal(files)
	return string(b)
}

func newFakeSlack(t *testing.T) *fakeSlack {
	f := &fakeSlack{}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseMultipartForm(1 << 20)
		token := cmp.Or(r.Form.Get("token"), strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		r.Form.Set("token", token)
		if strings.HasPrefix(r.URL.Path, "/apps.") {
			f.managed(w, r)
			return
		}
		if name, ok := strings.CutPrefix(r.URL.Path, "/files-pri/"); ok {
			if f.noFiles {
				http.Redirect(w, r, "/signin?redir="+url.QueryEscape(r.URL.Path), http.StatusFound)
				return
			}
			fmt.Fprint(w, sent[name])
			return
		}
		if r.URL.Path == "/signin" {
			fmt.Fprint(w, "<html>Sign in</html>")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/conversations.invite":
			f.invited = append(f.invited, r.Form.Get("users")+" to "+r.Form.Get("channel"))
			fmt.Fprint(w, `{"ok":true,"channel":{"id":"C1"}}`)
		case "/chat.postMessage":
			if token == f.mute {
				fmt.Fprint(w, `{"ok":false,"error":"account_inactive"}`)
				return
			}
			f.posts = append(f.posts, r.Form)
			fmt.Fprintf(w, `{"ok":true,"channel":%q,"ts":"200.%d"}`, r.Form.Get("channel"), len(f.posts))
		case "/chat.update":
			f.updates = append(f.updates, r.Form)
			fmt.Fprintf(w, `{"ok":true,"channel":%q,"ts":%q}`, r.Form.Get("channel"), r.Form.Get("ts"))
		case "/chat.postEphemeral":
			f.whispers = append(f.whispers, r.Form)
			fmt.Fprint(w, `{"ok":true,"message_ts":"300.1"}`)
		case "/files.getUploadURLExternal":
			fmt.Fprintf(w, `{"ok":true,"upload_url":"%s/upload","file_id":"F1"}`, f.srv.URL)
		case "/upload":
			fmt.Fprint(w, "OK")
		case "/files.completeUploadExternal":
			f.files = append(f.files, r.Form)
			fmt.Fprint(w, `{"ok":true,"files":[{"id":"F1","title":"shot.png"}]}`)
		case "/auth.test":
			if token == "xoxb-A1" {
				fmt.Fprint(w, `{"ok":true,"user_id":"UBOSS","team_id":"T1"}`)
				return
			}
			fmt.Fprint(w, `{"ok":true,"user_id":"UBOT","team_id":"T1","url":"https://acme.slack.com/"}`)
		case "/conversations.replies":
			fmt.Fprint(w, `{"ok":true,"messages":[{"user":"U1","text":"Shall we do billing first?","ts":"50.1"},
				{"user":"U2","text":"Yes, in January","ts":"50.2","files":`+f.inThread()+`},{"user":"U1","text":"<@UBOT> what do you think?","ts":"50.3"}]}`)
		case "/conversations.list":
			fmt.Fprint(w, `{"ok":true,"channels":[{"id":"CIN","name":"inside","is_member":true},{"id":"COUT","name":"outside","is_member":false}]}`)
		case "/conversations.info":
			f.infos++
			if r.Form.Get("channel") != "CIN" {
				fmt.Fprint(w, `{"ok":false,"error":"channel_not_found"}`)
				return
			}
			fmt.Fprint(w, `{"ok":true,"channel":{"id":"CIN","name":"inside","is_member":true,"num_members":3,"purpose":{"value":"What we plan"}}}`)
		case "/conversations.join":
			if f.noJoin {
				fmt.Fprint(w, `{"ok":false,"error":"missing_scope"}`)
				return
			}
			f.joined = append(f.joined, r.Form.Get("channel"))
			fmt.Fprintf(w, `{"ok":true,"channel":{"id":%q}}`, r.Form.Get("channel"))
		case "/users.info":
			names := map[string]string{"U1": "Jan", "U2": "Eva"}
			fmt.Fprintf(w, `{"ok":true,"user":{"id":%q,"name":"x","profile":{"display_name":%q}}}`, r.Form.Get("user"), names[r.Form.Get("user")])
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeSlack) client(token string) *goslack.Client {
	return goslack.New(token, goslack.OptionAPIURL(f.srv.URL+"/"))
}

func (f *fakeSlack) find(t *testing.T, text string) url.Values {
	t.Helper()
	for _, p := range f.posts {
		if strings.Contains(p.Get("text"), text) {
			return p
		}
	}
	t.Fatalf("no post with %q in %v", text, f.posts)
	return nil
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
