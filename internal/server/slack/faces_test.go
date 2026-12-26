package slack_test

import (
	"os"
	"path"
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
		_, err := f.d.Tasks.Say(f.ctx, task.ID, tasks.Author{Kind: tasks.AuthorAgent, Name: "a", DisplayName: "A", Icon: ":mag:", Face: face}, "I am <"+face+">", nil)
		f.must(err)
	}
	f.syncAll(task.ID)

	if p := f.api.find(t, "I am <>"); p.Get("icon_emoji") != ":mag:" || p.Get("icon_url") != "" {
		t.Fatalf("without a face %v", p)
	}
	for _, face := range config.Faces {
		p := f.api.find(t, "I am <"+face+">")
		file := path.Base(p.Get("icon_url"))
		if file != "uf-"+face+".png" || p.Get("icon_emoji") != "" {
			t.Fatalf("%s has %v", face, p)
		}
		if _, err := os.Stat("../../../docs/faces/" + file); err != nil {
			t.Error(err)
		}
	}
}
