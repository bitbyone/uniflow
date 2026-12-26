package memstore

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/blocks"
	"github.com/bitbyone/uniflow/internal/server/core/mcps"
)

// mcps.Store

// mcpWhole is a server with what else is kept of it, as a copy.
func (d *data) mcpWhole(v mcps.Server) mcps.Server {
	v.HasSecret = d.mcpSecrets[v.ID] != ""
	v.Tools = append([]mcps.Tool{}, v.Tools...)
	return v
}

func (s *Store) ListMCPServers(ctx context.Context) ([]mcps.Server, error) {
	return with(s, ctx, func(d *data) ([]mcps.Server, error) {
		out := sorted(d.mcpServers, nil)
		for i := range out {
			out[i] = d.mcpWhole(out[i])
		}
		slices.SortFunc(out, func(a, b mcps.Server) int { return cmp.Compare(a.Name, b.Name) })
		return out, nil
	})
}

func (s *Store) GetMCPServer(ctx context.Context, id int64) (mcps.Server, error) {
	return with(s, ctx, func(d *data) (mcps.Server, error) {
		v, err := get(d.mcpServers, id, "MCP server")
		return d.mcpWhole(v), err
	})
}

func (s *Store) LockMCPServer(ctx context.Context, id int64) (mcps.Server, error) {
	return s.GetMCPServer(ctx, id)
}

func (d *data) mcpNamed(v mcps.Server) error {
	for _, o := range d.mcpServers {
		if o.Name == v.Name && o.ID != v.ID {
			return fmt.Errorf("MCP server %s: %w", v.Name, core.ErrConflict)
		}
	}
	return nil
}

func (s *Store) CreateMCPServer(ctx context.Context, v *mcps.Server) error {
	return do(s, ctx, func(d *data) error {
		if err := d.mcpNamed(*v); err != nil {
			return err
		}
		v.ID, v.CreatedAt = d.next(), s.now()
		d.mcpServers[v.ID] = *v
		return nil
	})
}

func (s *Store) UpdateMCPServer(ctx context.Context, v mcps.Server) error {
	return do(s, ctx, func(d *data) error {
		if err := d.mcpNamed(v); err != nil {
			return err
		}
		v.Tools = d.mcpServers[v.ID].Tools
		return put(d.mcpServers, v.ID, v, "MCP server")
	})
}

func (s *Store) DeleteMCPServer(ctx context.Context, id int64) error {
	return do(s, ctx, func(d *data) error {
		if _, err := get(d.mcpServers, id, "MCP server"); err != nil {
			return err
		}
		delete(d.mcpServers, id)
		delete(d.mcpSecrets, id)
		d.dropBlocks(func(b blocks.Block) bool { return b.ServerID == id })
		return nil
	})
}

func (s *Store) PutMCPTools(ctx context.Context, serverID int64, tools []mcps.Tool) error {
	return do(s, ctx, func(d *data) error {
		v, err := get(d.mcpServers, serverID, "MCP server")
		v.Tools = slices.Clone(tools)
		if err == nil {
			d.mcpServers[serverID] = v
			for id, b := range d.blocks {
				if b.Tools != nil && b.ServerID == serverID {
					b.Tools = slices.DeleteFunc(slices.Clone(b.Tools), func(name string) bool {
						return !slices.ContainsFunc(tools, func(t mcps.Tool) bool { return t.Name == name })
					})
					d.blocks[id] = b
				}
			}
		}
		return err
	})
}

func (s *Store) MCPSecret(ctx context.Context, serverID int64) (string, error) {
	return with(s, ctx, func(d *data) (string, error) { return d.mcpSecrets[serverID], nil })
}

func (s *Store) PutMCPSecret(ctx context.Context, serverID int64, secret string) error {
	return do(s, ctx, func(d *data) error { d.mcpSecrets[serverID] = secret; return nil })
}

func (s *Store) PutRunMCP(ctx context.Context, runID int64, given []mcps.Given) error {
	return do(s, ctx, func(d *data) error { d.runMCP[runID] = slices.Clone(given); return nil })
}

func (s *Store) ListRunMCP(ctx context.Context, runID int64) ([]mcps.Given, error) {
	return with(s, ctx, func(d *data) ([]mcps.Given, error) { return slices.Clone(d.runMCP[runID]), nil })
}
