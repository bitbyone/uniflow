package blocks

import (
	"context"
	"slices"
)

// Node is a block as a persona gets it: where it is placed, and whether a
// level turns it off or replaces it.
type Node struct {
	// BlockID is the block as placed; Block is the one it gives, another
	// where a level replaces it.
	BlockID int64 `json:"block_id"`
	Block   Block `json:"block"`
	// Level is where its list is, and Rank where that level is in the
	// chain: the higher, the narrower.
	Level Level `json:"level"`
	Rank  int   `json:"rank"`
	// Path names the groups it is in, the outermost first.
	Path []string `json:"path"`
	// OffAt and ReplacedAt are the levels that turn it off or replace it.
	OffAt      *Level `json:"off_at"`
	ReplacedAt *Level `json:"replaced_at"`
	// Repeated is a block given already, higher up; Under one in a group
	// that is off or repeated.
	Repeated bool   `json:"repeated"`
	Under    bool   `json:"under"`
	Blocks   []Node `json:"blocks"`
}

// On says whether the persona gets it.
func (n Node) On() bool { return n.OffAt == nil && !n.Repeated && !n.Under }

// Placed is a level's list as a persona gets it.
type Placed struct {
	Level
	Nodes []Node `json:"nodes"`
}

// Tree is all the blocks a persona gets, level by level.
type Tree struct {
	Levels []Placed `json:"levels"`
}

// Given are the blocks it gets, in the order of the prompt, a group before
// what it holds.
func (t Tree) Given() []Node {
	var out []Node
	var walk func(ns []Node)
	walk = func(ns []Node) {
		for _, n := range ns {
			if n.On() {
				out = append(out, n)
				walk(n.Blocks)
			}
		}
	}
	for _, l := range t.Levels {
		walk(l.Nodes)
	}
	return out
}

// Chain is the levels a persona gets in a project, what is common first.
// Without a persona or a project, it is the levels of those there are.
func Chain(persona string, projectID int64) []Level {
	out := []Level{{}}
	if persona != "" {
		out = append(out, Level{Persona: persona})
	}
	if projectID != 0 {
		out = append(out, Level{ProjectID: projectID})
		if persona != "" {
			out = append(out, Level{Persona: persona, ProjectID: projectID})
		}
	}
	return out
}

// Resolve is what a persona gets in a project now; either may be left
// out, to see what a level is given.
func (s *Service) Resolve(ctx context.Context, persona string, projectID int64) (Tree, error) {
	l, err := s.Layout(ctx)
	if err != nil {
		return Tree{}, err
	}
	return resolve(l, Chain(persona, projectID)), nil
}

func resolve(l Layout, chain []Level) Tree {
	in := func(at Level) bool { return slices.Contains(chain, at) }
	var overrides []Override
	for _, o := range l.Overrides {
		if in(o.Level) {
			overrides = append(overrides, o)
		}
	}
	// Of two levels that replace a block, the narrower one counts.
	slices.SortStableFunc(overrides, func(a, b Override) int {
		return slices.Index(chain, a.Level) - slices.Index(chain, b.Level)
	})
	seen := map[int64]bool{}
	var node func(id int64, at Level, rank int, path []string, under bool) Node
	node = func(id int64, at Level, rank int, path []string, under bool) Node {
		n := Node{BlockID: id, Level: at, Rank: rank, Path: path, Under: under}
		gives := id
		for _, o := range overrides {
			if o.BlockID != id {
				continue
			}
			if o.Off && n.OffAt == nil {
				n.OffAt = &o.Level
			}
			if o.Replacement != 0 {
				n.ReplacedAt, gives = &o.Level, o.Replacement
			}
		}
		n.Block, _ = l.block(gives)
		if n.OffAt == nil && !under {
			n.Repeated = seen[gives]
			seen[gives] = true
		}
		hidden := !n.On()
		inner := append(slices.Clone(path), n.Block.Name)
		for _, k := range n.Block.Blocks {
			n.Blocks = append(n.Blocks, node(k, at, rank, inner, hidden))
		}
		return n
	}
	t := Tree{Levels: []Placed{}}
	for rank, at := range chain {
		p := Placed{Level: at, Nodes: []Node{}}
		for _, id := range l.list(at) {
			p.Nodes = append(p.Nodes, node(id, at, rank, []string{}, false))
		}
		t.Levels = append(t.Levels, p)
	}
	return t
}

// Reached is a persona in a project that gets a block.
type Reached struct {
	ProjectID int64  `json:"project_id"`
	Persona   string `json:"persona"`
}

// Reach says who gets a block now, in every project.
func (s *Service) Reach(ctx context.Context, id int64) ([]Reached, error) {
	l, err := s.Layout(ctx)
	if err != nil {
		return nil, err
	}
	ps, err := s.Projects.List(ctx)
	if err != nil {
		return nil, err
	}
	out := []Reached{}
	for _, p := range ps {
		for _, m := range p.Members() {
			given := resolve(l, Chain(m, p.ID)).Given()
			if slices.ContainsFunc(given, func(n Node) bool { return n.BlockID == id || n.Block.ID == id }) {
				out = append(out, Reached{ProjectID: p.ID, Persona: m})
			}
		}
	}
	return out, nil
}
