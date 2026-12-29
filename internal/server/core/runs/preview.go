package runs

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/blocks"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/knowledge"
	"github.com/bitbyone/uniflow/internal/server/core/mcps"
	"github.com/bitbyone/uniflow/internal/server/core/threads"
)

// outset is all uniflow gives an agent at the start of a run. Dispatch and
// the preview are both made of it, so what a person sees is what an agent
// gets (ADR 0025).
type outset struct {
	tree      blocks.Tree
	parts     []Part
	knowledge knowledge.Brief
	mcp       mcps.Brief
	// links lead to what it does not get.
	links []knowledge.Link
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
	b, err := s.blocks(ctx, persona.Name, agent, tm.project.ID)
	if err != nil {
		return b, err
	}
	// say adds a text of uniflow's; everything else a prompt holds is the
	// person's (ADR 0027). Once one fails, it says nothing more.
	var failed error
	say := func(kind PartKind, key config.TextKey, data map[string]any) {
		if failed == nil {
			var text string
			text, failed = s.Config.Say(ctx, key, data)
			b.add(kind, key, nil, text)
		}
	}
	if tm.project.Room {
		say(PartAsked, config.TextRoom, map[string]any{"ThreadID": tm.thread.ID, "Title": tm.thread.Title, "Room": tm.project.Name, "Persona": persona.DisplayName})
	} else {
		say(PartAsked, config.TextAsked, map[string]any{"ThreadID": tm.thread.ID, "Title": tm.thread.Title, "Project": tm.project.Name, "Persona": persona.DisplayName})
	}
	say(PartThread, config.TextThread, map[string]any{"Thread": thread})
	say(PartWork, config.TextWork, map[string]any{"JobToken": token, "Persona": persona.DisplayName})
	key, data, err := s.teamwork(ctx, tm, persona.Name)
	if err != nil {
		return b, err
	}
	if key != "" {
		say(PartTeam, key, data)
	}
	if tm.project.Room {
		say(PartCompany, config.TextCompany, nil)
	}
	if tm.flow != nil && persona.Name == tm.lead {
		data, err := stepData(tm)
		if err != nil {
			return b, fmt.Errorf("%w: %w", err, core.ErrInvalid)
		}
		say(PartStep, config.TextStep, data)
	}
	return b, failed
}

// blocks is what the blocks of a persona in a project give, either of them
// left out to see a level alone: their texts in order, and uniflow's lists
// of the skills, documents and MCP servers they give (ADR 0028).
func (s *Service) blocks(ctx context.Context, persona, agent string, projectID int64) (outset, error) {
	var b outset
	var err error
	if b.tree, err = s.Blocks.Resolve(ctx, persona, projectID); err != nil {
		return b, err
	}
	given := b.tree.Given()
	var krefs []knowledge.Ref
	var mrefs []mcps.Ref
	for _, n := range given {
		switch g := n.Block; g.Kind {
		case blocks.Skill, blocks.Doc:
			krefs = append(krefs, knowledge.Ref{Block: g.ID, ItemID: g.ItemID, SourceID: g.SourceID, Rank: n.Rank})
		case blocks.MCP:
			mrefs = append(mrefs, mcps.Ref{Block: g.ID, ServerID: g.ServerID, Tools: g.Tools, Rank: n.Rank})
		}
	}
	if b.knowledge, err = s.Knowledge.Brief(ctx, agent, krefs); err != nil {
		return b, err
	}
	if b.mcp, err = s.MCPs.Brief(ctx, mrefs); err != nil {
		return b, err
	}
	fill, err := s.Blocks.Filler(ctx, persona, projectID)
	if err != nil {
		return b, err
	}
	var texts []knowledge.Text
	for _, n := range given {
		switch g := n.Block; {
		case g.Kind == blocks.Text:
			b.add(PartBlock, "", &n, fill(b.knowledge.Fill(g.Text, g.ProjectID)))
			texts = append(texts, knowledge.Text{Block: g.ID, ProjectID: g.ProjectID, Text: g.Text})
		case g.Kind == blocks.Group && g.Heading:
			b.add(PartBlock, "", &n, "# "+g.Name)
		}
	}
	b.links = b.knowledge.Missing(texts, projectID)
	for _, g := range []struct {
		kind PartKind
		key  config.TextKey
		list string
	}{
		{PartSkills, config.TextSkills, b.knowledge.Skills},
		{PartDocs, config.TextDocs, b.knowledge.Docs},
		{PartMCP, config.TextMCP, b.mcp.List},
	} {
		if g.list == "" {
			continue
		}
		text, err := s.Config.Say(ctx, g.key, map[string]any{"List": g.list})
		if err != nil {
			return b, err
		}
		b.add(g.kind, g.key, nil, text)
	}
	return b, nil
}

// add puts a part after those there are; an empty one adds nothing.
func (b *outset) add(kind PartKind, said config.TextKey, n *blocks.Node, text string) {
	if text == "" {
		return
	}
	if len(b.parts) > 0 {
		text = "\n\n" + text
	}
	if n != nil {
		n = &blocks.Node{BlockID: n.BlockID, Block: blocks.Block{ID: n.Block.ID, Kind: n.Block.Kind, Name: n.Block.Name}, Level: n.Level, Rank: n.Rank, Path: n.Path}
	}
	b.parts = append(b.parts, Part{Kind: kind, Said: said, Block: n, Text: text, Tokens: core.Tokens(text)})
}

// Preview is all a run of a persona in a project would be given now, on a
// thread yet to come. Without the persona or the project, it is what a
// level's blocks give, uniflow's texts of a run aside.
type Preview struct {
	Persona config.Persona `json:"persona"`
	Lead    bool           `json:"lead"`
	// Flow is the one the project's threads run by default: each step then
	// adds what it is to do.
	Flow      string             `json:"flow"`
	Tree      blocks.Tree        `json:"tree"`
	Parts     []Part             `json:"parts"`
	Knowledge []knowledge.Choice `json:"knowledge"`
	MCP       []mcps.Choice      `json:"mcp"`
	// Links are the mentions and links that lead to what it does not get.
	Links []knowledge.Link `json:"links"`
	// Tokens are about what it all takes, the thread and its conversation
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
	ThreadID int64     `json:"thread_id"`
	Persona  string    `json:"persona"`
	At       time.Time `json:"at"`
	Start    int64     `json:"start"`
	Size     int64     `json:"size"`
	// Own is what the agent brings itself, uniflow's tools with it: what
	// is left of Start without what uniflow gave.
	Own int64 `json:"own"`
}

// previewThread stands for the number of the thread yet to come.
const previewThread = 9876543210

// Preview is what a run of the persona in the project would be given now;
// with either left out, what that level's blocks give.
func (s *Service) Preview(ctx context.Context, projectID int64, name string) (Preview, error) {
	var out Preview
	var b outset
	if name != "" {
		persona, err := s.Config.Persona(ctx, name)
		if err != nil {
			return out, err
		}
		out.Persona = persona
	}
	if projectID == 0 || name == "" {
		if projectID != 0 {
			if _, err := s.Projects.Get(ctx, projectID); err != nil {
				return out, err
			}
		}
		var err error
		if b, err = s.blocks(ctx, name, cmp.Or(out.Persona.Agent, "claude"), projectID); err != nil {
			return out, err
		}
	} else {
		p, err := s.Projects.Get(ctx, projectID)
		if err != nil {
			return out, err
		}
		if !p.Member(name) {
			return out, fmt.Errorf("persona %s in project %s: %w", name, p.Name, core.ErrNotFound)
		}
		tm := team{thread: threads.Thread{ID: previewThread, ProjectID: p.ID, Title: "<the thread>"}, project: p, lead: p.Persona}
		if b, err = s.outset(ctx, tm, out.Persona, out.Persona.Agent, "<the conversation>", "<job token>"); err != nil {
			return out, err
		}
		for i, part := range b.parts {
			b.parts[i].Text = strings.ReplaceAll(part.Text, fmt.Sprint(previewThread), "<thread>")
		}
		out.Lead, out.Flow = name == p.Persona, p.DefaultFlow
	}
	out.Tree, out.Parts, out.MCPTokens, out.Tokens = b.tree, append([]Part{}, b.parts...), b.mcp.Tokens, b.tokens()
	out.Knowledge = append([]knowledge.Choice{}, b.knowledge.Choices...)
	out.Links = b.links
	out.MCP = append([]mcps.Choice{}, b.mcp.Choices...)
	if name == "" {
		return out, nil
	}
	r, err := s.Store.LastMeasured(ctx, out.Persona.Agent, out.Persona.Model)
	if errors.Is(err, core.ErrNotFound) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	out.Measured = &Measured{ThreadID: r.ThreadID, Persona: r.Persona, At: r.CreatedAt, Start: r.Usage.ContextStart, Size: r.Usage.ContextSize,
		Own: max(0, r.Usage.ContextStart-r.GivenTokens)}
	return out, nil
}

// Agent is a persona in a project, with what it gets there.
type Agent struct {
	ProjectID int64  `json:"project_id"`
	Persona   string `json:"persona"`
	// Blocks are those it gets, as placed and as replaced; Items and
	// Servers what they give.
	Blocks  []int64          `json:"blocks"`
	Items   []int64          `json:"items"`
	Servers []int64          `json:"servers"`
	Links   []knowledge.Link `json:"links"`
}

// Agents is what every persona gets in every project it works in.
func (s *Service) Agents(ctx context.Context) ([]Agent, error) {
	ps, err := s.Projects.List(ctx)
	if err != nil {
		return nil, err
	}
	out := []Agent{}
	for _, p := range ps {
		for _, m := range p.Members() {
			persona, err := s.Config.Persona(ctx, m)
			if err != nil {
				return nil, err
			}
			b, err := s.blocks(ctx, m, persona.Agent, p.ID)
			if err != nil {
				return nil, err
			}
			a := Agent{ProjectID: p.ID, Persona: m, Blocks: []int64{}, Items: []int64{}, Servers: []int64{}, Links: b.links}
			for _, n := range b.tree.Given() {
				a.Blocks = append(a.Blocks, n.BlockID)
				if n.Block.ID != n.BlockID {
					a.Blocks = append(a.Blocks, n.Block.ID)
				}
			}
			for _, c := range b.knowledge.Choices {
				if c.InsteadOf == 0 {
					a.Items = append(a.Items, c.ItemID)
				}
			}
			for _, c := range b.mcp.Choices {
				a.Servers = append(a.Servers, c.ServerID)
			}
			out = append(out, a)
		}
	}
	return out, nil
}
