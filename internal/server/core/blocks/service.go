package blocks

import (
	"cmp"
	"context"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/config"
	"github.com/bitbyone/uniflow/internal/server/core/knowledge"
	"github.com/bitbyone/uniflow/internal/server/core/mcps"
	"github.com/bitbyone/uniflow/internal/server/core/projects"
)

type Deps struct {
	Store     Store
	Tx        core.TxRunner
	Pub       core.Publisher
	Config    *config.Service
	Projects  *projects.Service
	Knowledge *knowledge.Service
	MCPs      *mcps.Service
}

type Service struct{ Deps }

func NewService(d Deps) *Service { return &Service{Deps: d} }

// catalog is what blocks may give and be placed for.
type catalog struct {
	knowledge knowledge.Registry
	mcp       mcps.Registry
	personas  []config.Persona
	projects  []projects.Project
}

func (s *Service) catalog(ctx context.Context) (catalog, error) {
	var c catalog
	var err error
	if c.knowledge, err = s.Knowledge.Registry(ctx); err != nil {
		return c, err
	}
	if c.mcp, err = s.MCPs.Registry(ctx); err != nil {
		return c, err
	}
	if c.personas, err = s.Config.Personas(ctx); err != nil {
		return c, err
	}
	c.projects, err = s.Projects.List(ctx)
	return c, err
}

func (s *Service) layout(ctx context.Context) (Layout, error) {
	var l Layout
	var err error
	if l.Blocks, err = s.Store.ListBlocks(ctx); err != nil {
		return l, err
	}
	if l.Lists, err = s.Store.ListLists(ctx); err != nil {
		return l, err
	}
	l.Overrides, err = s.Store.ListOverrides(ctx)
	return l, err
}

// Layout is all there is, a skill, a document or a server named as it is
// now.
func (s *Service) Layout(ctx context.Context) (Layout, error) {
	l, err := s.layout(ctx)
	if err != nil {
		return l, err
	}
	c, err := s.catalog(ctx)
	if err != nil {
		return l, err
	}
	for i := range l.Blocks {
		if b := &l.Blocks[i]; b.Kind != Text && b.Kind != Group {
			b.Name = c.name(*b)
		}
	}
	return l, nil
}

func (c catalog) name(b Block) string {
	for _, i := range c.knowledge.Items {
		if b.ItemID != 0 && i.ID == b.ItemID {
			return i.Name
		}
	}
	for _, src := range c.knowledge.Sources {
		if b.SourceID != 0 && src.ID == b.SourceID {
			if src.Name != "" {
				return src.Name
			}
			name := strings.TrimSuffix(path.Base(src.URL), ".git")
			if src.Dir != "" {
				name += "/" + src.Dir
			}
			return name
		}
	}
	for _, srv := range c.mcp.Servers {
		if b.ServerID != 0 && srv.ID == b.ServerID {
			return srv.Name
		}
	}
	return b.Name
}

// Change is what the person changes at once. A new block has an ID below
// 0, by which the rest of the change names it.
type Change struct {
	Blocks    []Block    `json:"blocks"`
	Lists     []List     `json:"lists"`
	Overrides []Override `json:"overrides"`
	Delete    []int64    `json:"delete"`
}

// Apply keeps a change, once all there is holds with it. It says which
// block each new one became.
func (s *Service) Apply(ctx context.Context, ch Change) (map[int64]int64, error) {
	made := made{}
	err := core.Commit(ctx, s.Tx, s.Pub, func(ctx context.Context) error {
		if err := s.write(ctx, ch, made); err != nil {
			return err
		}
		if err := s.forget(ctx); err != nil {
			return err
		}
		l, err := s.layout(ctx)
		if err != nil {
			return err
		}
		c, err := s.catalog(ctx)
		if err != nil {
			return err
		}
		if err := cmp.Or(c.check(l), c.checkTexts(ch.Blocks)); err != nil {
			return fmt.Errorf("%w: %w", err, core.ErrInvalid)
		}
		core.OutboxFrom(ctx).Publish(core.LiveEvent{Kind: core.LiveConfigUpdated})
		return nil
	})
	return made, err
}

// made is the block each new one of a change became.
type made map[int64]int64

func (m made) id(x int64) (int64, error) {
	if x >= 0 {
		return x, nil
	}
	if v, ok := m[x]; ok {
		return v, nil
	}
	return 0, fmt.Errorf("the change names a new block %d it does not make: %w", x, core.ErrInvalid)
}

func (m made) ids(xs []int64) ([]int64, error) {
	out := make([]int64, 0, len(xs))
	for _, x := range xs {
		v, err := m.id(x)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

// write makes the new blocks first, for the rest to name them.
func (s *Service) write(ctx context.Context, ch Change, made made) error {
	cur, err := s.Store.ListBlocks(ctx)
	if err != nil {
		return err
	}
	for _, b := range ch.Blocks {
		if b.ID >= 0 {
			continue
		}
		n := clean(b)
		n.ID, n.Blocks = 0, nil
		if err := s.Store.CreateBlock(ctx, &n); err != nil {
			return err
		}
		made[b.ID] = n.ID
		cur = append(cur, n)
	}
	for _, b := range ch.Blocks {
		if err := s.update(ctx, b, cur, made); err != nil {
			return err
		}
	}
	for _, d := range ch.Delete {
		if d, err = made.id(d); err != nil {
			return err
		}
		if err := s.Store.DeleteBlock(ctx, d); err != nil {
			return err
		}
	}
	for _, l := range ch.Lists {
		if l.Blocks, err = made.ids(l.Blocks); err != nil {
			return err
		}
		if err := s.Store.PutList(ctx, l); err != nil {
			return err
		}
	}
	for _, o := range ch.Overrides {
		if o.BlockID, err = made.id(o.BlockID); err != nil {
			return err
		}
		if o.Replacement, err = made.id(o.Replacement); err != nil {
			return err
		}
		if err := s.Store.PutOverride(ctx, o); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) update(ctx context.Context, b Block, cur []Block, made made) error {
	var err error
	if b.ID, err = made.id(b.ID); err != nil {
		return err
	}
	i := slices.IndexFunc(cur, func(c Block) bool { return c.ID == b.ID })
	if i < 0 {
		return fmt.Errorf("block %d: %w", b.ID, core.ErrNotFound)
	}
	b = clean(b)
	if b.Kind != cur[i].Kind || b.ProjectID != cur[i].ProjectID {
		return fmt.Errorf("%s: a block keeps its kind and where it is defined: %w", b.Name, core.ErrInvalid)
	}
	if b.Blocks, err = made.ids(b.Blocks); err != nil {
		return err
	}
	return s.Store.UpdateBlock(ctx, b)
}

// Renamed keeps the mentions of a skill or a document that is called
// otherwise now (knowledge.Mentions).
func (s *Service) Renamed(ctx context.Context, was, now string, projectID int64) error {
	bs, err := s.Store.ListBlocks(ctx)
	if err != nil {
		return err
	}
	for _, b := range bs {
		if b.Kind != Text || projectID != 0 && b.ProjectID != projectID {
			continue
		}
		text, changed := knowledge.Rename(b.Text, was, now)
		if !changed {
			continue
		}
		b.Text = text
		if err := s.Store.UpdateBlock(ctx, b); err != nil {
			return err
		}
		core.OutboxFrom(ctx).Publish(core.LiveEvent{Kind: core.LiveConfigUpdated})
	}
	return nil
}

// Share makes a project's block the company's, for every project to use,
// and with it all of the project it needs: the blocks it holds, and the
// skills, documents and servers they give or mention.
func (s *Service) Share(ctx context.Context, id int64) error {
	return core.Commit(ctx, s.Tx, s.Pub, func(ctx context.Context) error {
		l, err := s.layout(ctx)
		if err != nil {
			return err
		}
		if _, ok := l.block(id); !ok {
			return fmt.Errorf("block %d: %w", id, core.ErrNotFound)
		}
		seen := map[int64]bool{}
		var share func(id int64) error
		share = func(id int64) error {
			b, ok := l.block(id)
			if !ok || seen[id] || b.ProjectID == 0 {
				return nil
			}
			seen[id] = true
			for _, k := range b.Blocks {
				if err := share(k); err != nil {
					return err
				}
			}
			if err := s.Knowledge.Share(ctx, b.ProjectID, b.ItemID, b.SourceID, b.Text); err != nil {
				return err
			}
			if b.ServerID != 0 {
				if err := s.MCPs.Share(ctx, b.ServerID); err != nil {
					return err
				}
			}
			return s.Store.ShareBlock(ctx, id)
		}
		if err := share(id); err != nil {
			return err
		}
		core.OutboxFrom(ctx).Publish(core.LiveEvent{Kind: core.LiveConfigUpdated})
		return nil
	})
}

// Seed gives a persona its first text, as uniflow brings it.
func (s *Service) Seed(ctx context.Context, persona, name, text string) error {
	_, err := s.Apply(ctx, Change{
		Blocks: []Block{{ID: -1, Kind: Text, Name: name, Text: text}},
		Lists:  []List{{Level: Level{Persona: persona}, Blocks: []int64{-1}}},
	})
	return err
}

// clean leaves a block only what its kind has.
func clean(b Block) Block {
	b.Name = strings.TrimSpace(b.Name)
	b.Text = strings.TrimSpace(strings.ReplaceAll(b.Text, "\r\n", "\n"))
	if b.Kind != Group {
		b.Blocks, b.Heading = nil, false
	}
	if b.Kind != Skill && b.Kind != Doc {
		b.ItemID, b.SourceID = 0, 0
	}
	if b.Kind != MCP {
		b.ServerID, b.Tools = 0, nil
	}
	if b.Kind != Text {
		b.Text = ""
	}
	if b.Kind != Text && b.Kind != Group {
		b.Name = ""
	}
	return b
}

// forget removes the blocks not in the library that nothing uses.
func (s *Service) forget(ctx context.Context) error {
	for {
		l, err := s.layout(ctx)
		if err != nil {
			return err
		}
		used := map[int64]bool{}
		for _, x := range l.Lists {
			for _, id := range x.Blocks {
				used[id] = true
			}
		}
		for _, b := range l.Blocks {
			for _, id := range b.Blocks {
				used[id] = true
			}
		}
		for _, o := range l.Overrides {
			used[o.Replacement] = true
		}
		gone := 0
		for _, b := range l.Blocks {
			if !b.Library && !used[b.ID] {
				if err := s.Store.DeleteBlock(ctx, b.ID); err != nil {
					return err
				}
				gone++
			}
		}
		if gone == 0 {
			return nil
		}
	}
}

// fits says whether a block defined in one project, or the company's
// with 0, may be used in another, or in the company's lists with 0.
func fits(block, in int64) bool { return block == 0 || block == in }

func (c catalog) check(l Layout) error {
	byID := map[int64]Block{}
	for _, b := range l.Blocks {
		byID[b.ID] = b
	}
	label := func(b Block) string { return cmp.Or(c.name(b), fmt.Sprintf("block %d", b.ID)) }
	for _, b := range l.Blocks {
		if b.ProjectID != 0 && !slices.ContainsFunc(c.projects, func(p projects.Project) bool { return p.ID == b.ProjectID }) {
			return fmt.Errorf("block %d is of a project there is not", b.ID)
		}
		if err := c.checkBlock(b, byID); err != nil {
			return fmt.Errorf("%s: %w", label(b), err)
		}
	}
	for _, b := range l.Blocks {
		if b.Kind == Group && holds(b.ID, b.ID, byID, map[int64]bool{}) {
			return fmt.Errorf("%s: a group cannot hold itself", b.Name)
		}
	}
	if err := c.checkLists(l.Lists, byID, label); err != nil {
		return err
	}
	return c.checkOverrides(l.Overrides, byID, label)
}

func (c catalog) checkLists(lists []List, byID map[int64]Block, label func(Block) string) error {
	for _, x := range lists {
		if err := c.checkLevel(x.Level); err != nil {
			return err
		}
		seen := map[int64]bool{}
		for _, id := range x.Blocks {
			b, ok := byID[id]
			if !ok {
				return fmt.Errorf("there is no block %d to place", id)
			}
			if !fits(b.ProjectID, x.ProjectID) {
				return fmt.Errorf("%s is of one project and is not seen elsewhere", label(b))
			}
			if seen[id] {
				return fmt.Errorf("%s is in the list twice", label(b))
			}
			seen[id] = true
		}
	}
	return nil
}

func (c catalog) checkOverrides(overrides []Override, byID map[int64]Block, label func(Block) string) error {
	for _, o := range overrides {
		if err := c.checkLevel(o.Level); err != nil {
			return err
		}
		b, ok := byID[o.BlockID]
		if !ok {
			return fmt.Errorf("there is no block %d to turn off or replace", o.BlockID)
		}
		if o.Replacement == 0 {
			continue
		}
		r, ok := byID[o.Replacement]
		switch {
		case !ok:
			return fmt.Errorf("there is no block %d to replace %s with", o.Replacement, label(b))
		case r.ID == b.ID:
			return fmt.Errorf("%s cannot replace itself", label(b))
		case r.Kind != b.Kind:
			return fmt.Errorf("%s can be replaced only by a block of its kind", label(b))
		case !fits(r.ProjectID, o.ProjectID):
			return fmt.Errorf("%s is of one project and is not seen elsewhere", label(r))
		}
	}
	return nil
}

func (c catalog) checkLevel(at Level) error {
	if at.Persona != "" && !slices.ContainsFunc(c.personas, func(p config.Persona) bool { return p.Name == at.Persona }) {
		return fmt.Errorf("there is no persona %s", at.Persona)
	}
	if at.ProjectID != 0 && !slices.ContainsFunc(c.projects, func(p projects.Project) bool { return p.ID == at.ProjectID }) {
		return fmt.Errorf("there is no project %d", at.ProjectID)
	}
	return nil
}

func (c catalog) checkBlock(b Block, byID map[int64]Block) error {
	switch b.Kind {
	case Text:
		if b.Name == "" {
			return fmt.Errorf("a text needs a name")
		}
	case Group:
		if b.Name == "" {
			return fmt.Errorf("a group needs a name")
		}
		seen := map[int64]bool{}
		for _, id := range b.Blocks {
			in, ok := byID[id]
			switch {
			case !ok:
				return fmt.Errorf("there is no block %d to hold", id)
			case seen[id]:
				return fmt.Errorf("it holds %s twice", c.name(in))
			case !fits(in.ProjectID, b.ProjectID):
				return fmt.Errorf("%s is of one project, and the group is for more", c.name(in))
			}
			seen[id] = true
		}
	case Skill, Doc:
		kind, project, ok := c.given(b)
		switch {
		case !ok:
			return fmt.Errorf("it gives no skill or document there is")
		case kind != knowledge.Kind(b.Kind):
			return fmt.Errorf("it gives a %s, not a %s", kind, b.Kind)
		case !fits(project, b.ProjectID):
			return fmt.Errorf("only its own project sees it: make it global first")
		}
	case MCP:
		i := slices.IndexFunc(c.mcp.Servers, func(s mcps.Server) bool { return s.ID == b.ServerID })
		if i < 0 {
			return fmt.Errorf("it gives no MCP server there is")
		}
		srv := c.mcp.Servers[i]
		if !fits(srv.ProjectID, b.ProjectID) {
			return fmt.Errorf("only its own project sees it: make it global first")
		}
		if b.Tools != nil && len(b.Tools) == 0 {
			return fmt.Errorf("choose a tool, or take the server away")
		}
		for _, name := range b.Tools {
			if !slices.ContainsFunc(srv.Tools, func(t mcps.Tool) bool { return t.Name == name }) {
				return fmt.Errorf("%s has no tool %s", srv.Name, name)
			}
		}
	default:
		return fmt.Errorf("there is no kind of block %q", b.Kind)
	}
	return nil
}

// given is the kind and the project of what a skill or a document gives.
func (c catalog) given(b Block) (knowledge.Kind, int64, bool) {
	if (b.ItemID == 0) == (b.SourceID == 0) {
		return "", 0, false
	}
	for _, i := range c.knowledge.Items {
		if i.ID == b.ItemID {
			return i.Kind, i.ProjectID, true
		}
	}
	for _, src := range c.knowledge.Sources {
		if src.ID == b.SourceID {
			return src.Kind, src.ProjectID, true
		}
	}
	return "", 0, false
}

// holds says whether a group holds a block, through other groups too.
func holds(group, block int64, byID map[int64]Block, seen map[int64]bool) bool {
	if seen[group] {
		return false
	}
	seen[group] = true
	for _, id := range byID[group].Blocks {
		if id == block || holds(id, block, byID, seen) {
			return true
		}
	}
	return false
}
