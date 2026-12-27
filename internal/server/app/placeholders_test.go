package app_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/blocks"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/mcps"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
)

func TestAPlaceholderBecomesItsValue(t *testing.T) {
	f := newFixture(t)
	me := config.DefaultPersona().Name
	f.savePersona(config.Persona{Name: "chief", DisplayName: "Boss", Description: "Mail @boss, not {{me.name}}", Agent: "claude"})
	f.tell(me, 0, "Who", "You are {{me.name}} in {{ project.name }}{{project.team}}, led by {{project.lead}}. Ask {{personas.chief.name}}: {{personas.chief.description}}. Leave ${{ me.token }} and {{ .Values.x }}.")

	want := "You are Engineer in " + f.project.Name + ", led by Engineer. Ask Boss: Mail @boss, not {{me.name}}. Leave ${{ me.token }} and {{ .Values.x }}."
	if got := told(f.preview(me)); !strings.Contains(got, want) {
		t.Fatalf("told %s", got)
	}

	f.savePersona(config.Persona{Name: "chief", DisplayName: "Šéf", Agent: "claude"})
	if got := told(f.preview(me)); !strings.Contains(got, "Ask Šéf: .") {
		t.Fatalf("after a rename, told %s", got)
	}

	// Of the persona alone, its project is not known yet.
	p, err := f.d.Runs.Preview(f.ctx, 0, me)
	f.must(err)
	if got := told(p); !strings.Contains(got, "You are Engineer in {{ project.name }}") {
		t.Fatalf("out of a project, told %s", got)
	}
}

func TestAPlaceholderIsOfAnyProjectRoomOrServer(t *testing.T) {
	f := newFixture(t)
	me := config.DefaultPersona().Name
	f.savePersona(config.Persona{Name: "chief", DisplayName: "Boss", Agent: "claude", Company: true})
	room, err := f.d.Projects.Save(f.ctx, projects.Project{Name: "all-hands", Env: "dev", Persona: "chief", Room: true})
	f.must(err)
	srv := f.tracker(mcps.Server{})
	f.tell(me, 0, "Others", fmt.Sprintf("Tell {{projects.%d.lead}} in {{projects.%d.name}} of {{projects.%d.name}} with {{mcp.%d.name}}.", room.ID, room.ID, f.project.ID, srv.ID))
	if got, want := told(f.preview(me)), "Tell Boss in all-hands of "+f.project.Name+" with "+srv.Name+"."; !strings.Contains(got, want) {
		t.Fatalf("told %s, not %s", got, want)
	}
	all, err := f.d.Blocks.Placeholders(f.ctx, "", 0)
	f.must(err)
	i := slices.IndexFunc(all, func(p blocks.Placeholder) bool { return p.Of == blocks.OfRooms && p.Label == "Name" })
	if i < 0 || all[i].Shown != "rooms.all-hands.name" || all[i].Key != fmt.Sprintf("projects.%d.name", room.ID) {
		t.Fatalf("the room is not among %+v", all)
	}

	f.must(f.d.MCPs.Remove(f.ctx, srv.ID))
	if got := told(f.preview(me)); !strings.Contains(got, fmt.Sprintf("with mcp.%d.name (not available).", srv.ID)) {
		t.Fatalf("once the server is gone, told %s", got)
	}
	// The text that names it does not stand in the way of others.
	f.tell(me, 0, "More", "{{me.name}}")
}

func TestATextHoldsOnlyPlaceholdersThereAre(t *testing.T) {
	f := newFixture(t)
	for _, text := range []string{"{{personas.nobody.name}}", "{{me.nme}}", "{{ project.x }}", "{{projects.99.name}}"} {
		_, err := f.place(config.DefaultPersona().Name, 0, blocks.Block{Kind: blocks.Text, Name: "Bad", Text: text})
		if !errors.Is(err, core.ErrInvalid) {
			t.Errorf("%s: %v", text, err)
		}
	}
}
