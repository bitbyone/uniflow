// Package blocks holds what personas are told and given, as blocks: texts,
// skills, documents, MCP servers and groups of them, placed in the lists
// of the company, a persona, a project and a persona in a project
// (ADR 0028).
package blocks

import (
	"context"
	"time"
)

// Kind is what a block is.
type Kind string

const (
	// Text is words the agent is told, as they are written, but for the
	// skills and documents it mentions, which become where those are, and
	// its placeholders, which become their values.
	Text Kind = "text"
	// Group is an ordered list of blocks.
	Group Kind = "group"
	// Skill and Doc give a skill or a document, or all of a source.
	Skill Kind = "skill"
	Doc   Kind = "doc"
	// MCP gives an MCP server, all of its allowed tools or some.
	MCP Kind = "mcp"
)

// Block is a piece of what a persona is told or given.
type Block struct {
	ID   int64 `json:"id"`
	Kind Kind  `json:"kind"`
	// ProjectID is the one project that may use it; 0 is the company, for
	// every project.
	ProjectID int64 `json:"project_id"`
	// Name is a text's or a group's; that of a skill, a document or a
	// server is the one it gives.
	Name string `json:"name"`
	Text string `json:"text"`
	// Blocks are a group's, in order.
	Blocks []int64 `json:"blocks"`
	// Heading puts a group's name above its blocks in the prompt.
	Heading bool `json:"heading"`
	// Library keeps it among the blocks, to be placed in more places. One that is not is
	// gone once nothing uses it.
	Library bool `json:"library"`
	// ItemID or SourceID is what a skill or a document gives: an item, or
	// all of a source.
	ItemID   int64 `json:"item_id"`
	SourceID int64 `json:"source_id"`
	ServerID int64 `json:"server_id"`
	// Tools are the only ones of the server's allowed tools it gives; nil
	// is all of them, those allowed later too.
	Tools     []string  `json:"tools"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Level is where a list is: the company's, with neither; a persona's
// everywhere; a project's, for its whole team; or a persona's in one
// project.
type Level struct {
	Persona   string `json:"persona"`
	ProjectID int64  `json:"project_id"`
}

// List is the blocks placed at a level, in order.
type List struct {
	Level
	Blocks []int64 `json:"blocks"`
}

// Override turns off a block a level inherits, or replaces it with
// another; neither is none.
type Override struct {
	Level
	BlockID     int64 `json:"block_id"`
	Off         bool  `json:"off"`
	Replacement int64 `json:"replacement"`
}

// Layout is all there is.
type Layout struct {
	Blocks    []Block    `json:"blocks"`
	Lists     []List     `json:"lists"`
	Overrides []Override `json:"overrides"`
}

func (l Layout) block(id int64) (Block, bool) {
	for _, b := range l.Blocks {
		if b.ID == id {
			return b, true
		}
	}
	return Block{}, false
}

func (l Layout) list(at Level) []int64 {
	for _, x := range l.Lists {
		if x.Level == at {
			return x.Blocks
		}
	}
	return nil
}

// Store keeps it.
type Store interface {
	// ListBlocks has a group's blocks and a server's tools with each.
	ListBlocks(ctx context.Context) ([]Block, error)
	CreateBlock(ctx context.Context, b *Block) error
	// UpdateBlock changes all of it but its kind and its project.
	UpdateBlock(ctx context.Context, b Block) error
	// ShareBlock makes a project's block the company's.
	ShareBlock(ctx context.Context, id int64) error
	// DeleteBlock takes it out of every list, group and override too.
	DeleteBlock(ctx context.Context, id int64) error
	ListLists(ctx context.Context) ([]List, error)
	// PutList makes a level's list this; an empty one is none.
	PutList(ctx context.Context, l List) error
	ListOverrides(ctx context.Context) ([]Override, error)
	// PutOverride keeps one, or takes it away when it neither turns off
	// nor replaces.
	PutOverride(ctx context.Context, o Override) error
}
