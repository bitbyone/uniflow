package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/bitbyone/uniflow/internal/server/core/mcps"
)

// mcps.Store

const mcpServerCols = `id, coalesce(project_id, 0), name, url, auth, header, secret <> '', checked_at, error, created_at`

func scanMCPServer(r pgx.CollectableRow) (v mcps.Server, err error) {
	err = r.Scan(&v.ID, &v.ProjectID, &v.Name, &v.URL, &v.Auth, &v.Header, &v.HasSecret, &v.CheckedAt, &v.Error, &v.CreatedAt)
	v.Tools = []mcps.Tool{}
	return v, err
}

func (s *Store) mcpTools(ctx context.Context, srvs []mcps.Server) error {
	at := map[int64]int{}
	ids := make([]int64, len(srvs))
	for i, v := range srvs {
		at[v.ID], ids[i] = i, v.ID
	}
	rows, err := s.q(ctx).Query(ctx, `
		SELECT server_id, name, title, description, input_schema, read_only, hash, allowed, was, decided
		FROM mcp_tools WHERE server_id = ANY($1) ORDER BY server_id, position`, ids)
	_, err = all(rows, err, func(r pgx.CollectableRow) (t mcps.Tool, err error) {
		var id int64
		err = r.Scan(&id, &t.Name, &t.Title, &t.Description, &t.InputSchema, &t.ReadOnly, &t.Hash, &t.Allowed, &t.Was, &t.Decided)
		if err == nil {
			srvs[at[id]].Tools = append(srvs[at[id]].Tools, t)
		}
		return t, err
	})
	return err
}

func (s *Store) ListMCPServers(ctx context.Context) ([]mcps.Server, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+mcpServerCols+` FROM mcp_servers ORDER BY name`)
	srvs, err := all(rows, err, scanMCPServer)
	if err != nil {
		return nil, err
	}
	return srvs, s.mcpTools(ctx, srvs)
}

func (s *Store) GetMCPServer(ctx context.Context, id int64) (mcps.Server, error) {
	return s.mcpServer(ctx, id, "")
}

func (s *Store) LockMCPServer(ctx context.Context, id int64) (mcps.Server, error) {
	return s.mcpServer(ctx, id, " FOR UPDATE")
}

func (s *Store) mcpServer(ctx context.Context, id int64, lock string) (mcps.Server, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+mcpServerCols+` FROM mcp_servers WHERE id = $1`+lock, id)
	v, err := one(rows, err, scanMCPServer, "MCP server", id)
	if err != nil {
		return v, err
	}
	srvs := []mcps.Server{v}
	err = s.mcpTools(ctx, srvs)
	return srvs[0], err
}

func (s *Store) CreateMCPServer(ctx context.Context, v *mcps.Server) error {
	return refused(s.q(ctx).QueryRow(ctx, `
		INSERT INTO mcp_servers (project_id, name, url, auth, header, checked_at, error)
		VALUES (NULLIF($1::bigint, 0), $2, $3, $4, $5, $6, $7) RETURNING id, created_at`,
		v.ProjectID, v.Name, v.URL, v.Auth, v.Header, v.CheckedAt, v.Error).Scan(&v.ID, &v.CreatedAt), "MCP server "+v.Name)
}

func (s *Store) UpdateMCPServer(ctx context.Context, v mcps.Server) error {
	tag, err := s.q(ctx).Exec(ctx, `
		UPDATE mcp_servers SET project_id = NULLIF($2::bigint, 0), name = $3, auth = $4, header = $5, checked_at = $6, error = $7
		WHERE id = $1`,
		v.ID, v.ProjectID, v.Name, v.Auth, v.Header, v.CheckedAt, v.Error)
	return affected(tag, refused(err, "MCP server "+v.Name), "MCP server", v.ID)
}

func (s *Store) DeleteMCPServer(ctx context.Context, id int64) error {
	tag, err := s.q(ctx).Exec(ctx, `DELETE FROM mcp_servers WHERE id = $1`, id)
	return affected(tag, err, "MCP server", id)
}

func (s *Store) PutMCPTools(ctx context.Context, serverID int64, tools []mcps.Tool) error {
	return s.InTx(ctx, func(ctx context.Context) error {
		names := make([]string, len(tools))
		for i, t := range tools {
			names[i] = t.Name
		}
		// Those that stay are kept in place: assignments refer to them.
		if _, err := s.q(ctx).Exec(ctx, `DELETE FROM mcp_tools WHERE server_id = $1 AND name <> ALL($2)`, serverID, names); err != nil {
			return err
		}
		for i, t := range tools {
			if _, err := s.q(ctx).Exec(ctx, `
				INSERT INTO mcp_tools (server_id, name, position, title, description, input_schema, read_only, hash, allowed, was, decided)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
				ON CONFLICT (server_id, name) DO UPDATE SET position = excluded.position, title = excluded.title,
					description = excluded.description, input_schema = excluded.input_schema, read_only = excluded.read_only,
					hash = excluded.hash, allowed = excluded.allowed, was = excluded.was, decided = excluded.decided`,
				serverID, t.Name, i, t.Title, t.Description, t.InputSchema, t.ReadOnly, t.Hash, t.Allowed, t.Was, t.Decided); err != nil {
				return refused(err, "tool "+t.Name)
			}
		}
		return nil
	})
}

func (s *Store) MCPSecret(ctx context.Context, serverID int64) (string, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT secret FROM mcp_servers WHERE id = $1`, serverID)
	sealed, err := one(rows, err, pgx.RowTo[string], "MCP server", serverID)
	if err != nil {
		return "", err
	}
	return s.open(sealed, "the MCP server's secret")
}

func (s *Store) PutMCPSecret(ctx context.Context, serverID int64, secret string) error {
	sealed, err := s.seal(secret)
	if err != nil {
		return err
	}
	tag, err := s.q(ctx).Exec(ctx, `UPDATE mcp_servers SET secret = $2 WHERE id = $1`, serverID, sealed)
	return affected(tag, err, "MCP server", serverID)
}

func (s *Store) ListMCPAssignments(ctx context.Context) ([]mcps.Assignment, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT id, server_id, coalesce(persona, ''), coalesce(project_id, 0),
			CASE WHEN only_some THEN ARRAY(SELECT tool FROM mcp_assignment_tools t WHERE t.assignment_id = a.id ORDER BY tool COLLATE "C") END
		FROM mcp_assignments a ORDER BY id`)
	return all(rows, err, func(r pgx.CollectableRow) (a mcps.Assignment, err error) {
		err = r.Scan(&a.ID, &a.ServerID, &a.Persona, &a.ProjectID, &a.Tools)
		return a, err
	})
}

func (s *Store) PutMCPAssignment(ctx context.Context, a *mcps.Assignment) error {
	return s.InTx(ctx, func(ctx context.Context) error {
		if err := s.q(ctx).QueryRow(ctx, `
			INSERT INTO mcp_assignments (server_id, persona, project_id, only_some)
			VALUES ($1, NULLIF($2::text, ''), NULLIF($3::bigint, 0), $4)
			ON CONFLICT ON CONSTRAINT mcp_assignment DO UPDATE SET only_some = $4 RETURNING id`,
			a.ServerID, a.Persona, a.ProjectID, a.Tools != nil).Scan(&a.ID); err != nil {
			return refused(err, "assignment")
		}
		if _, err := s.q(ctx).Exec(ctx, `DELETE FROM mcp_assignment_tools WHERE assignment_id = $1`, a.ID); err != nil {
			return err
		}
		_, err := s.q(ctx).Exec(ctx, `
			INSERT INTO mcp_assignment_tools (assignment_id, server_id, tool) SELECT DISTINCT $1::bigint, $2::bigint, unnest($3::text[])`,
			a.ID, a.ServerID, a.Tools)
		return refused(err, "assignment")
	})
}

func (s *Store) DeleteMCPAssignment(ctx context.Context, id int64) error {
	tag, err := s.q(ctx).Exec(ctx, `DELETE FROM mcp_assignments WHERE id = $1`, id)
	return affected(tag, err, "assignment", id)
}

func (s *Store) PutRunMCP(ctx context.Context, runID int64, given []mcps.Given) error {
	return s.InTx(ctx, func(ctx context.Context) error {
		if _, err := s.q(ctx).Exec(ctx, `DELETE FROM run_mcp WHERE run_id = $1`, runID); err != nil {
			return err
		}
		for _, g := range given {
			if _, err := s.q(ctx).Exec(ctx, `INSERT INTO run_mcp (run_id, name, server_id, tools) VALUES ($1, $2, $3, $4)`,
				runID, g.Name, g.ServerID, g.Tools); err != nil {
				return refused(err, g.Name)
			}
		}
		return nil
	})
}

func (s *Store) ListRunMCP(ctx context.Context, runID int64) ([]mcps.Given, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT coalesce(server_id, 0), name, tools FROM run_mcp WHERE run_id = $1 ORDER BY name`, runID)
	return all(rows, err, func(r pgx.CollectableRow) (g mcps.Given, err error) {
		err = r.Scan(&g.ServerID, &g.Name, &g.Tools)
		return g, err
	})
}
