package slack_test

import (
	"net/url"
	"os"
	"path"
	"strings"
	"testing"

	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/tasks"
	"github.com/bitbyone/uniflow/internal/server/slack"
)

func TestAPostHasTheFaceOfItsPersona(t *testing.T) {
	f := newFixture(t)
	f.must(f.slack.HandleMessage(f.ctx, slack.Incoming{Channel: "C1", User: "U1", Text: "Hello", TS: "100.1"}))
	task, _ := f.d.Tasks.BySlackThread(f.ctx, "C1", "100.1")
	for _, face := range append([]string{""}, config.Faces...) {
		_, err := f.d.Tasks.Say(f.ctx, task.ID, tasks.Author{Kind: tasks.AuthorAgent, Name: "a", DisplayName: "A", Icon: ":mag:", Face: face}, "I am ("+face+")", nil)
		f.must(err)
	}
	f.syncAll(task.ID)

	if p := f.api.find(t, "I am ()"); p.Get("icon_emoji") != ":mag:" || p.Get("icon_url") != "" {
		t.Fatalf("without a face %v", p)
	}
	for _, face := range config.Faces {
		p := f.api.find(t, "I am ("+face+")")
		file := path.Base(p.Get("icon_url"))
		if file != "uf-"+face+".png" || p.Get("icon_emoji") != "" {
			t.Fatalf("%s has %v", face, p)
		}
		if _, err := os.Stat("../../../docs/faces/" + file); err != nil {
			t.Error(err)
		}
	}
}

func TestAnUploadedFaceIsLoadedFromThePublicAddress(t *testing.T) {
	f := newFixture(t)
	f.must(f.slack.HandleMessage(f.ctx, slack.Incoming{Channel: "C1", User: "U1", Text: "Hello", TS: "100.1"}))
	task, _ := f.d.Tasks.BySlackThread(f.ctx, "C1", "100.1")
	face := strings.Repeat("a", 64)
	say := func(text string) url.Values {
		_, err := f.d.Tasks.Say(f.ctx, task.ID, tasks.Author{Kind: tasks.AuthorAgent, Name: "a", DisplayName: "A", Icon: ":mag:", Face: face}, text, nil)
		f.must(err)
		f.syncAll(task.ID)
		return f.api.find(t, text)
	}

	if p := say("Unseen"); p.Get("icon_emoji") != ":mag:" || p.Get("icon_url") != "" {
		t.Fatalf("without a public address %v", p)
	}
	f.public = "https://box.ts.net:8443"
	if p := say("Seen"); p.Get("icon_url") != "https://box.ts.net:8443/avatars/"+face+".png" || p.Get("icon_emoji") != "" {
		t.Fatalf("with a public address %v", p)
	}
}
