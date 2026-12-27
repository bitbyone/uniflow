package memstore

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/blocks"
	"github.com/bitbyone/uniflow/internal/server/core/mcps"
)

func (s *Store) ListBlocks(ctx context.Context) ([]blocks.Block, error) {
	return with(s, ctx, func(d *data) ([]blocks.Block, error) {
		out := sorted(d.blocks, nil)
		for i := range out {
			out[i].Blocks, out[i].Tools = slices.Clone(out[i].Blocks), slices.Clone(out[i].Tools)
		}
		return out, nil
	})
}

func (s *Store) CreateBlock(ctx context.Context, b *blocks.Block) error {
	return do(s, ctx, func(d *data) error {
		if err := d.blockRefs(*b); err != nil {
			return err
		}
		d.seq++
		b.ID, b.UpdatedAt = d.seq, s.now()
		d.blocks[b.ID] = *b
		return nil
	})
}

func (s *Store) UpdateBlock(ctx context.Context, b blocks.Block) error {
	return do(s, ctx, func(d *data) error {
		cur, err := get(d.blocks, b.ID, "block")
		if err != nil {
			return err
		}
		if err := d.blockRefs(b); err != nil {
			return err
		}
		b.Kind, b.ProjectID, b.UpdatedAt = cur.Kind, cur.ProjectID, s.now()
		d.blocks[b.ID] = b
		return nil
	})
}

// blockRefs refuses a block that gives what there is not, as foreign keys
// do.
func (d *data) blockRefs(b blocks.Block) error {
	_, item := d.items[b.ItemID]
	_, src := d.sources[b.SourceID]
	srv, server := d.mcpServers[b.ServerID]
	switch {
	case b.ItemID != 0 && !item, b.SourceID != 0 && !src, b.ServerID != 0 && !server:
		return fmt.Errorf("block %s gives what there is not: %w", b.Name, core.ErrInvalid)
	case b.ProjectID != 0 && d.projects[b.ProjectID].ID == 0:
		return fmt.Errorf("block %s: no project %d: %w", b.Name, b.ProjectID, core.ErrInvalid)
	}
	for _, t := range b.Tools {
		if !slices.ContainsFunc(srv.Tools, func(x mcps.Tool) bool { return x.Name == t }) {
			return fmt.Errorf("%s has no tool %s: %w", srv.Name, t, core.ErrInvalid)
		}
	}
	for _, id := range b.Blocks {
		if _, ok := d.blocks[id]; !ok {
			return fmt.Errorf("no block %d: %w", id, core.ErrInvalid)
		}
	}
	return nil
}

func (s *Store) ShareBlock(ctx context.Context, id int64) error {
	return do(s, ctx, func(d *data) error {
		b, err := get(d.blocks, id, "block")
		if err != nil {
			return err
		}
		b.ProjectID, b.UpdatedAt = 0, s.now()
		d.blocks[id] = b
		return nil
	})
}

func (s *Store) DeleteBlock(ctx context.Context, id int64) error {
	return do(s, ctx, func(d *data) error {
		if _, err := get(d.blocks, id, "block"); err != nil {
			return err
		}
		d.dropBlocks(func(b blocks.Block) bool { return b.ID == id })
		return nil
	})
}

// dropBlocks removes the blocks that match, from every list, group and
// override too.
func (d *data) dropBlocks(match func(blocks.Block) bool) {
	gone := map[int64]bool{}
	for id, b := range d.blocks {
		if match(b) {
			gone[id] = true
			delete(d.blocks, id)
		}
	}
	if len(gone) == 0 {
		return
	}
	out := func(id int64) bool { return gone[id] }
	for at, l := range d.lists {
		d.lists[at] = slices.DeleteFunc(slices.Clone(l), out)
	}
	for id, b := range d.blocks {
		if slices.ContainsFunc(b.Blocks, out) {
			b.Blocks = slices.DeleteFunc(slices.Clone(b.Blocks), out)
			d.blocks[id] = b
		}
	}
	maps.DeleteFunc(d.overrides, func(_ overridden, o blocks.Override) bool { return gone[o.BlockID] || gone[o.Replacement] })
}

func (s *Store) ListLists(ctx context.Context) ([]blocks.List, error) {
	return with(s, ctx, func(d *data) ([]blocks.List, error) {
		out := []blocks.List{}
		for at, l := range d.lists {
			if len(l) > 0 {
				out = append(out, blocks.List{Level: at, Blocks: slices.Clone(l)})
			}
		}
		slices.SortFunc(out, func(a, b blocks.List) int { return levelOrder(a.Level, b.Level) })
		return out, nil
	})
}

func levelOrder(a, b blocks.Level) int {
	return cmp.Or(cmp.Compare(a.ProjectID, b.ProjectID), cmp.Compare(a.Persona, b.Persona))
}

func (s *Store) PutList(ctx context.Context, l blocks.List) error {
	return do(s, ctx, func(d *data) error {
		if err := d.level(l.Level); err != nil {
			return err
		}
		for _, id := range l.Blocks {
			if _, ok := d.blocks[id]; !ok {
				return fmt.Errorf("no block %d: %w", id, core.ErrInvalid)
			}
		}
		d.lists[l.Level] = slices.Clone(l.Blocks)
		return nil
	})
}

// level refuses a level of a persona or a project there is not.
func (d *data) level(at blocks.Level) error {
	if _, ok := d.personas[at.Persona]; at.Persona != "" && !ok {
		return fmt.Errorf("no persona %s: %w", at.Persona, core.ErrInvalid)
	}
	if _, ok := d.projects[at.ProjectID]; at.ProjectID != 0 && !ok {
		return fmt.Errorf("no project %d: %w", at.ProjectID, core.ErrInvalid)
	}
	return nil
}

func (s *Store) ListOverrides(ctx context.Context) ([]blocks.Override, error) {
	return with(s, ctx, func(d *data) ([]blocks.Override, error) {
		out := slices.Collect(maps.Values(d.overrides))
		slices.SortFunc(out, func(a, b blocks.Override) int {
			if c := levelOrder(a.Level, b.Level); c != 0 {
				return c
			}
			return cmp.Compare(a.BlockID, b.BlockID)
		})
		return out, nil
	})
}

func (s *Store) PutOverride(ctx context.Context, o blocks.Override) error {
	return do(s, ctx, func(d *data) error {
		k := overridden{o.Level, o.BlockID}
		if !o.Off && o.Replacement == 0 {
			delete(d.overrides, k)
			return nil
		}
		if err := d.level(o.Level); err != nil {
			return err
		}
		for _, id := range []int64{o.BlockID, o.Replacement} {
			if _, ok := d.blocks[id]; id != 0 && !ok {
				return fmt.Errorf("no block %d: %w", id, core.ErrInvalid)
			}
		}
		d.overrides[k] = o
		return nil
	})
}
