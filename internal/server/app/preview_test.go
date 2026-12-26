package app_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/bitbyone/uniflow/internal/protocol"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/knowledge"
	"github.com/bitbyone/uniflow/internal/server/core/mcps"
	"github.com/bitbyone/uniflow/internal/server/core/runs"
)

func TestThePreviewIsWhatARunIsGiven(t *testing.T) {
	f := newFixture(t)
	me := config.DefaultPersona().Name
	f.savePersona(config.Persona{Name: "reviewer", Agent: "claude"})
	f.tell("reviewer", 0, "Role", "Review.")
	f.tell(me, 0, "Role", "Work well.")
	f.project.Team = []string{"reviewer"}
	var err error
	f.project, err = f.d.Projects.Save(f.ctx, f.project)
	f.must(err)
	f.tell(me, f.project.ID, "Here", "Never touch {{.Task}} by hand.\n")
	f.give(f.write(knowledge.Skill, 0, "", skillText("review", "Reviews")), me, 0, false)
	f.give(f.write(knowledge.Doc, 0, "style.md", "Use tabs."), me, f.project.ID, true)
	f.give(f.write(knowledge.Doc, 0, "map.md", "# The map"), "", f.project.ID, false)
	f.mcp.tools = []mcps.Offer{offered("search")}
	srv := f.tracker(mcps.Server{})
	f.allow(srv, "search")
	f.assign(srv, me, 0)

	p := f.preview(me)
	f.worker("w1", 1)
	task := f.open("Do it")
	got := f.gw.lastStart(t)

	text := ""
	kinds := []runs.PartKind{}
	sum := p.MCPTokens
	for _, part := range p.Parts {
		text += part.Text
		kinds = append(kinds, part.Kind)
		sum += part.Tokens
	}
	// The default persona's role, its own text, and what it is told and
	// given whole only here.
	if want := []runs.PartKind{runs.PartBlock, runs.PartBlock, runs.PartBlock, runs.PartBlock, runs.PartSkills, runs.PartDocs, runs.PartMCP,
		runs.PartTask, runs.PartThread, runs.PartWork, runs.PartTeam}; !slices.Equal(kinds, want) {
		t.Fatalf("parts %v", kinds)
	}
	text = strings.NewReplacer("#<task>", "#"+strconv.FormatInt(task.ID, 10), "task-<task>", "task-"+strconv.FormatInt(task.ID, 10),
		"<the task>", "Do it", "<the conversation>", "jan (human): Do it", "<job token>", got.JobToken).Replace(text)
	if text != got.Prompt {
		t.Fatalf("preview\n%s\n\nrun\n%s", text, got.Prompt)
	}
	if !strings.Contains(got.Prompt, "Work well.\n\nNever touch {{.Task}} by hand.\n\n<document path=\"uniflow-knowledge/style.md\">\nUse tabs.\n</document>\n\n# Your skills") {
		t.Fatalf("prompt %s", got.Prompt)
	}
	if p.MCPTokens == 0 || p.Tokens != sum || !p.Lead || p.Measured != nil {
		t.Fatalf("preview %+v", p)
	}
	for _, c := range p.Knowledge {
		if !strings.Contains(got.Prompt, c.Prompt) || c.Tokens == 0 || (c.OnUse == 0) != c.Always {
			t.Errorf("choice %+v", c)
		}
	}
}

func TestThePreviewSaysWhatDoesNotGetInAndWhy(t *testing.T) {
	f := newFixture(t)
	me := config.DefaultPersona().Name
	wide := f.write(knowledge.Skill, 0, "", skillText("review", "For all"))
	own := f.write(knowledge.Skill, f.project.ID, "", skillText("review", "For here"))
	f.give(wide, me, 0, false)
	f.give(own, me, f.project.ID, false)
	f.mcp.tools = []mcps.Offer{offered("search")}
	f.assign(f.tracker(mcps.Server{}), me, 0)

	p := f.preview(me)

	if len(p.Knowledge) != 2 || p.Knowledge[0].ItemID != own.ID || p.Knowledge[1].InsteadOf != own.ID || p.Knowledge[1].Tokens != 0 {
		t.Fatalf("knowledge %+v", p.Knowledge)
	}
	if len(p.MCP) != 1 || p.MCP[0].LeftOut == "" || p.MCPTokens != 0 {
		t.Fatalf("servers %+v", p.MCP)
	}
}

func TestThePreviewMeasuresTheAgentByItsLastRun(t *testing.T) {
	f := newFixture(t)
	me := config.DefaultPersona().Name
	f.worker("w1", 1)
	f.open("Do it")
	run := f.gw.lastStart(t).RunID
	f.started(run)
	f.must(f.d.Runs.RunUsage(f.ctx, "w1", protocol.RunUsage{RunID: run, Usage: protocol.Usage{ContextStart: 30_000, ContextUsed: 50_000, ContextSize: 200_000}}))

	p := f.preview(me)

	if m := p.Measured; m == nil || m.Start != 30_000 || m.Size != 200_000 || m.Own >= 30_000 || m.Own < 25_000 {
		t.Fatalf("measured %+v", p.Measured)
	}

	persona := p.Persona
	persona.Model = "another"
	f.savePersona(persona)
	if p := f.preview(me); p.Measured != nil {
		t.Fatalf("another model's measure: %+v", p.Measured)
	}
}

func (f *fixture) preview(persona string) runs.Preview {
	f.t.Helper()
	p, err := f.d.Runs.Preview(f.ctx, f.project.ID, persona)
	f.must(err)
	return p
}

func (f *fixture) savePersona(p config.Persona) {
	f.t.Helper()
	_, err := f.d.Config.SavePersona(f.ctx, p)
	f.must(err)
}
