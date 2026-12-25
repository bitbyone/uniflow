package runs

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/knowledge"
	"github.com/bitbyone/uniflow/internal/server/core/mcps"
	"github.com/bitbyone/uniflow/internal/server/core/tasks"
)

// outset is all uniflow gives an agent at the start of a run. Dispatch and
// the preview are both made of it, so what a person sees is what an agent
// gets (ADR 0025).
type outset struct {
	parts     []Part
	knowledge knowledge.Brief
	mcp       mcps.Brief
}

func (b outset) prompt() string {
	var out strings.Builder
	for _, p := range b.parts {
		out.WriteString(p.Text)
	}
	return out.String()
}

// tokens are about what it takes of the agent's context.
func (b outset) tokens() int64 {
	n := b.mcp.Tokens
	for _, p := range b.parts {
		n += p.Tokens
	}
	return n
}

func (s *Service) outset(ctx context.Context, tm team, persona config.Persona, agent, thread, token string) (outset, error) {
	var b outset
	own, err := renderPrompt(promptData{Task: tm.task, Project: tm.project, Persona: persona, Thread: thread, JobToken: token})
	if err != nil {
		return b, fmt.Errorf("%w: %w", err, core.ErrInvalid)
	}
	b.add(PartInstructions, "", own)
	// say adds a text of uniflow's; everything else a prompt holds is the
	// person's (ADR 0027). Once one fails, it says nothing more.
	var failed error
	say := func(kind PartKind, key config.TextKey, data map[string]any) {
		if failed == nil {
			var text string
			text, failed = s.Config.Say(ctx, key, data)
			b.add(kind, key, text)
		}
	}
	inProject, err := s.Projects.Instructions(ctx, tm.project.ID, persona.Name)
	if err != nil {
		return b, err
	}
	if inProject != "" {
		say(PartProject, config.TextProject, map[string]any{"Text": inProject, "Project": tm.project.Name})
	}
	leavesOut := func(field string) bool { return !strings.Contains(persona.PromptTemplate, field) }
	if leavesOut(".Task") {
		say(PartTask, config.TextTask, map[string]any{"TaskID": tm.task.ID, "Title": tm.task.Title, "Project": tm.project.Name, "Persona": persona.DisplayName})
	}
	if leavesOut(".Thread") {
		say(PartThread, config.TextThread, map[string]any{"Thread": thread})
	}
	if leavesOut(".JobToken") {
		say(PartWork, config.TextWork, map[string]any{"JobToken": token, "Persona": persona.DisplayName})
	}
	key, data, err := s.teamwork(ctx, tm, persona.Name)
	if err != nil {
		return b, err
	}
	if key != "" {
		say(PartTeam, key, data)
	}
	if tm.project.Operator {
		say(PartOperator, config.TextOperator, nil)
	}
	if tm.flow != nil && persona.Name == tm.lead {
		data, err := stepData(tm)
		if err != nil {
			return b, fmt.Errorf("%w: %w", err, core.ErrInvalid)
		}
		say(PartStep, config.TextStep, data)
	}
	if b.knowledge, err = s.Knowledge.Brief(ctx, persona.Name, agent, tm.project.ID); err != nil {
		return b, err
	}
	if b.mcp, err = s.MCPs.Brief(ctx, persona.Name, tm.project.ID); err != nil {
		return b, err
	}
	for _, g := range []struct {
		kind        PartKind
		key         config.TextKey
		field, gets string
	}{
		{PartSkills, config.TextSkills, "List", b.knowledge.Skills},
		{PartDocs, config.TextDocs, "List", b.knowledge.Docs},
		{PartAlways, config.TextAlways, "Documents", b.knowledge.Always},
		{PartMCP, config.TextMCP, "List", b.mcp.List},
	} {
		if g.gets != "" {
			say(g.kind, g.key, map[string]any{g.field: g.gets})
		}
	}
	return b, failed
}

// add puts a part after those there are; an empty one adds nothing.
func (b *outset) add(kind PartKind, said config.TextKey, text string) {
	if text == "" {
		return
	}
	if len(b.parts) > 0 {
		text = "\n\n" + text
	}
	b.parts = append(b.parts, Part{Kind: kind, Said: said, Text: text, Tokens: core.Tokens(text)})
}

// Preview is all a run of a persona in a project would be given now, on a
// task yet to come.
type Preview struct {
	Persona config.Persona `json:"persona"`
	Lead    bool           `json:"lead"`
	// Flow is the one the project's tasks run by default: each step then
	// adds what it is to do.
	Flow string `json:"flow"`
	// Instructions are what the persona is told only in the project.
	Instructions string             `json:"instructions"`
	Parts        []Part             `json:"parts"`
	Knowledge    []knowledge.Choice `json:"knowledge"`
	MCP          []mcps.Choice      `json:"mcp"`
	// Tokens are about what it all takes, the task and its conversation
	// aside; MCPTokens the tools of the MCP servers alone.
	Tokens    int64 `json:"tokens"`
	MCPTokens int64 `json:"mcp_tokens"`
	// Measured is nil when no run of its agent and model said how full its
	// context was.
	Measured *Measured `json:"measured"`
}

// Measured is what the latest run of an agent with a model said of its
// context at its start.
type Measured struct {
	TaskID  int64     `json:"task_id"`
	Persona string    `json:"persona"`
	At      time.Time `json:"at"`
	Start   int64     `json:"start"`
	Size    int64     `json:"size"`
	// Own is what the agent brings itself, uniflow's tools with it: what
	// is left of Start without what uniflow gave.
	Own int64 `json:"own"`
}

// previewTask stands for the number of the task yet to come.
const previewTask = 9876543210

// Preview is what a run of the persona in the project would be given now.
func (s *Service) Preview(ctx context.Context, projectID int64, name string) (Preview, error) {
	p, err := s.Projects.Get(ctx, projectID)
	if err != nil {
		return Preview{}, err
	}
	if !p.Member(name) {
		return Preview{}, fmt.Errorf("persona %s in project %s: %w", name, p.Name, core.ErrNotFound)
	}
	persona, err := s.Config.Persona(ctx, name)
	if err != nil {
		return Preview{}, err
	}
	tm := team{task: tasks.Task{ID: previewTask, ProjectID: p.ID, Title: "<the task>"}, project: p, lead: p.Persona}
	b, err := s.outset(ctx, tm, persona, persona.Agent, "<the conversation>", "<job token>")
	if err != nil {
		return Preview{}, err
	}
	for i, part := range b.parts {
		b.parts[i].Text = strings.ReplaceAll(part.Text, fmt.Sprint(previewTask), "<task>")
	}
	out := Preview{Persona: persona, Lead: name == p.Persona, Flow: p.DefaultFlow, Parts: b.parts, MCPTokens: b.mcp.Tokens, Tokens: b.tokens(),
		Knowledge: append([]knowledge.Choice{}, b.knowledge.Choices...), MCP: append([]mcps.Choice{}, b.mcp.Choices...)}
	if out.Instructions, err = s.Projects.Instructions(ctx, p.ID, name); err != nil {
		return out, err
	}
	r, err := s.Store.LastMeasured(ctx, persona.Agent, persona.Model)
	if errors.Is(err, core.ErrNotFound) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	out.Measured = &Measured{TaskID: r.TaskID, Persona: r.Persona, At: r.CreatedAt, Start: r.Usage.ContextStart, Size: r.Usage.ContextSize,
		Own: max(0, r.Usage.ContextStart-r.GivenTokens)}
	return out, nil
}
