package slack_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/threads"
	"github.com/bitbyone/uniflow/internal/server/slack"
)

// managed is Slack's side of apps made by an app.
func (f *fakeSlack) managed(w http.ResponseWriter, r *http.Request) {
	method, app := strings.TrimPrefix(r.URL.Path, "/"), r.Form.Get("app_id")
	if r.Form.Get("token") != "xoxp-test" {
		fmt.Fprint(w, `{"ok":false,"error":"not_allowed_token_type"}`)
		return
	}
	var m struct {
		Features struct {
			Bot struct {
				Name string `json:"display_name"`
			} `json:"bot_user"`
		} `json:"features"`
	}
	_ = json.Unmarshal([]byte(r.Form.Get("manifest")), &m)
	switch method {
	case "apps.manifest.create":
		f.did = append(f.did, "make "+m.Features.Bot.Name)
		fmt.Fprint(w, `{"ok":true,"app_id":"A1","app_token":"xapp-A1","credentials":{}}`)
	case "apps.manifest.update":
		f.did = append(f.did, "rename "+app+" "+m.Features.Bot.Name)
		fmt.Fprint(w, `{"ok":true,"app_id":"A1","permissions_updated":false}`)
	case "apps.icon.set":
		file, _, err := r.FormFile("file")
		if err != nil {
			fmt.Fprint(w, `{"ok":false,"error":"missing_arguments"}`)
			return
		}
		head := make([]byte, 4)
		_, _ = io.ReadFull(file, head)
		f.did = append(f.did, fmt.Sprintf("picture %s %q", app, head[1:]))
		fmt.Fprint(w, `{"ok":true}`)
	case "apps.managedInstall":
		if f.noInstall != "" {
			fmt.Fprintf(w, `{"ok":false,"error":%q}`, f.noInstall)
			return
		}
		f.did = append(f.did, "install "+app)
		fmt.Fprint(w, `{"ok":true,"app_id":"A1","team_id":"T1","api_access_tokens":{"bot_access_token":"xoxb-A1"}}`)
	case "apps.manifest.delete":
		f.did = append(f.did, "delete "+app)
		fmt.Fprint(w, `{"ok":true}`)
	default:
		http.NotFound(w, r)
	}
}

// boss is the chief of the room, renamed, with an app of its own.
func (f *fixture) boss() {
	f.t.Helper()
	f.room()
	f.rename("Boss", "chief")
	f.must(f.d.Config.GiveSlackApp(f.ctx, "chief"))
}

func (f *fixture) rename(name, face string) {
	f.t.Helper()
	_, err := f.d.Config.SavePersona(f.ctx, config.Persona{Name: "chief", DisplayName: name, Face: face, Agent: "claude", Company: true})
	f.must(err)
}

func TestAPersonaIsGivenAnAppOfItsOwn(t *testing.T) {
	f := newFixture(t)
	f.boss()

	if want := []string{"make Boss", `picture A1 "PNG"`, "install A1"}; !slices.Equal(f.api.did, want) {
		t.Fatalf("did %q", f.api.did)
	}
	if !slices.Equal(f.api.invited, []string{"UBOSS to CR"}) {
		t.Fatalf("invited %q", f.api.invited)
	}
	f.rename("Head", "robot")
	f.must(f.slack.Sync(f.ctx, core.LiveEvent{Kind: core.LiveConfigUpdated}))
	f.must(f.slack.Sync(f.ctx, core.LiveEvent{Kind: core.LiveConfigUpdated}))
	if want := []string{"rename A1 Head", `picture A1 "PNG"`}; !slices.Equal(f.api.did[3:], want) {
		t.Fatalf("after a new name and face, did %q", f.api.did[3:])
	}

	f.must(f.d.Config.TakeSlackApp(f.ctx, "chief"))
	if apps, err := f.d.Config.SlackAppList(f.ctx); err != nil || len(apps) != 0 || f.api.did[5] != "delete A1" {
		t.Fatalf("apps %+v, %v, did %q", apps, err, f.api.did)
	}
}

func TestAnAppThatWasNotInstalledIsNotMadeTwice(t *testing.T) {
	f := newFixture(t)
	f.room()
	f.api.noInstall = "service_limits_exceeded"
	err := f.d.Config.GiveSlackApp(f.ctx, "chief")
	if !errors.Is(err, core.ErrConflict) || !strings.Contains(err.Error(), "as many apps as its plan allows") || strings.Contains(err.Error(), "xoxp") {
		t.Fatalf("got %v", err)
	}
	f.api.noInstall = ""
	f.must(f.d.Config.GiveSlackApp(f.ctx, "chief"))
	if want := []string{"make Chief", "install A1"}; !slices.Equal(f.api.did, want) {
		t.Fatalf("did %q", f.api.did)
	}
}

func TestAMentionOfItsAppIsSaidToThePersona(t *testing.T) {
	f := newFixture(t)
	f.boss()
	for i, m := range []struct{ text, title string }{
		{"<@UBOSS> how do we stand?", "@chief how do we stand?"},
		{"<@UBOSS>: how do we stand?", "@chief how do we stand?"},
		{"Hey <@UBOSS>, how do we stand?", "@chief Hey Boss, how do we stand?"},
		{"<@UOTHER> lunch?", ""},
	} {
		ts := fmt.Sprintf("%d.1", i+1)
		f.must(f.slack.HandleMessage(f.ctx, slack.Incoming{Channel: "CR", User: "U1", Text: m.text, TS: ts}))
		got, err := f.d.Threads.BySlack(f.ctx, "CR", ts)
		if (err == nil) != (m.title != "") || got.Title != m.title || err == nil && got.Lead != "chief" {
			t.Errorf("%q: %+v, %v", m.text, got, err)
		}
	}
	// In a channel it does not work in, it is only a name.
	f.must(f.slack.HandleMessage(f.ctx, slack.Incoming{Channel: "C1", User: "U1", Text: "<@UBOSS> wants a logo", TS: "9.1"}))
	if got, _ := f.d.Threads.BySlack(f.ctx, "C1", "9.1"); got.Title != "Boss wants a logo" || got.Lead != "engineer" {
		t.Errorf("in another channel: %+v", got)
	}
}

func TestAPersonaWithAnAppPostsAsItself(t *testing.T) {
	f := newFixture(t)
	f.boss()
	f.must(f.slack.HandleMessage(f.ctx, slack.Incoming{Channel: "CR", User: "U1", Text: "<@UBOSS> pick one", TS: "1.1"}))
	thread, _ := f.d.Threads.BySlack(f.ctx, "CR", "1.1")
	_, err := f.d.Runs.ToolCall(f.ctx, "w1", protocol.ToolCall{CallID: "c1", RunID: f.startRun(thread.ID), Tool: protocol.ToolAskHuman,
		Args: json.RawMessage(`{"question":"Which?","options":["Postgres"]}`)})
	f.must(err)
	f.syncAll(thread.ID)

	if p := f.api.find(t, "Which?"); p.Get("token") != "xoxb-A1" || p.Get("username") != "" || !strings.Contains(p.Get("blocks"), "uniflow_answer_0") {
		t.Fatalf("post %v", p)
	}
	qs, _ := f.d.Threads.Questions(f.ctx, thread.ID)
	f.must(f.slack.HandleAction(f.ctx, "uniflow_answer_0", fmt.Sprintf("%d|Postgres", qs[0].ID), "U1"))
	f.must(f.slack.Sync(f.ctx, core.LiveEvent{Kind: core.LiveQuestionUpdated, ThreadID: thread.ID, ID: qs[0].ID}))
	if u := f.api.updates[len(f.api.updates)-1]; u.Get("token") != "xoxb-A1" || !strings.Contains(u.Get("text"), "answered") {
		t.Fatalf("update %v", u)
	}

	// Once its app is put out, uniflow speaks for it as for the others.
	f.api.mute = "xoxb-A1"
	_, err = f.d.Threads.Say(f.ctx, thread.ID, threads.Author{Kind: threads.AuthorAgent, Name: "chief", DisplayName: "Boss", Icon: ":compass:"}, "Still here", nil)
	f.must(err)
	f.syncAll(thread.ID)
	if p := f.api.find(t, "Still here"); p.Get("token") != "xoxb-test" || p.Get("username") != "Boss" {
		t.Fatalf("post %v", p)
	}
}
