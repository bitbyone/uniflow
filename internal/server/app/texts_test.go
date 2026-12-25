package app_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/config"
)

func TestAPersonChangesWhatUniflowTellsAgents(t *testing.T) {
	f := newFixture(t)
	me := config.DefaultPersona().Name
	f.savePersona(config.Persona{Name: me, Agent: "claude", PromptTemplate: "Work well."})
	f.must(f.d.Config.SaveText(f.ctx, config.TextWork, "Your token is {{.JobToken}}."))
	f.must(f.d.Config.SaveText(f.ctx, config.TextNotify, "{{.From}} wrote: read_messages!"))
	f.worker("w1", 1)
	task := f.open("Do it")
	got := f.gw.lastStart(t)

	if !strings.HasSuffix(got.Prompt, "\n\nYour token is "+got.JobToken+".") || strings.Contains(got.Prompt, "How you work") {
		t.Fatalf("prompt %s", got.Prompt)
	}
	f.started(got.RunID)
	_, err := f.d.Tasks.Post(f.ctx, task.ID, "And tests", "jan", "")
	f.must(err)
	if n := len(f.gw.delivers); n != 1 || !strings.EqualFold(f.gw.delivers[0].Text, "jan wrote: read_messages!") {
		t.Fatalf("delivered %+v", f.gw.delivers)
	}

	f.must(f.d.Config.ResetText(f.ctx, config.TextWork))
	if p := f.preview(me); !strings.Contains(p.Parts[len(p.Parts)-1].Text, "# How you work") {
		t.Fatalf("after the reset %+v", p.Parts)
	}
}

func TestATextAgentsCouldNotWorkWithIsRefused(t *testing.T) {
	f := newFixture(t)
	for key, text := range map[config.TextKey]string{
		config.TextWork:   "Work well.",
		config.TextTask:   "Do {{.Titel}}",
		config.TextStep:   "{{if eq .Round 1}}{{.Do}}{{end}}",
		config.TextNotify: "You have mail.",
		config.TextThread: "{{.Thread",
	} {
		if err := f.d.Config.SaveText(f.ctx, key, text); !errors.Is(err, core.ErrInvalid) {
			t.Errorf("%s: %v", key, err)
		}
	}
	if err := f.d.Config.SaveText(f.ctx, "other", "x"); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("an unknown one: %v", err)
	}
}

func TestUniflowsOwnTextsHold(t *testing.T) {
	f := newFixture(t)
	texts, err := f.d.Config.Texts(f.ctx)
	f.must(err)
	for _, x := range texts {
		f.must(f.d.Config.SaveText(f.ctx, x.Key, x.Default+"\n"))
	}
	texts, err = f.d.Config.Texts(f.ctx)
	f.must(err)
	for _, x := range texts {
		if x.ChangedAt != nil || x.Text != x.Default || x.About == "" || x.Tokens == 0 {
			t.Errorf("text %+v", x)
		}
	}
}
