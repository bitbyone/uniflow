package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/core/knowledge"
)

// knowledge.Store

const sourceCols = `id, kind, coalesce(project_id, 0), url, ref, dir, commit, update_commit, skipped, checked_at, error, created_at`

func scanSource(r pgx.CollectableRow) (s knowledge.Source, err error) {
	err = r.Scan(&s.ID, &s.Kind, &s.ProjectID, &s.URL, &s.Ref, &s.Dir, &s.Commit, &s.Update, &s.Skipped, &s.CheckedAt, &s.Error, &s.CreatedAt)
	return s, err
}

func (s *Store) ListSources(ctx context.Context) ([]knowledge.Source, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+sourceCols+` FROM knowledge_sources ORDER BY id`)
	return all(rows, err, scanSource)
}

func (s *Store) GetSource(ctx context.Context, id int64) (knowledge.Source, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+sourceCols+` FROM knowledge_sources WHERE id = $1`, id)
	return one(rows, err, scanSource, "source", id)
}

func (s *Store) LockSource(ctx context.Context, id int64) (knowledge.Source, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT `+sourceCols+` FROM knowledge_sources WHERE id = $1 FOR UPDATE`, id)
	return one(rows, err, scanSource, "source", id)
}

func (s *Store) CreateSource(ctx context.Context, v *knowledge.Source) error {
	return refused(s.q(ctx).QueryRow(ctx, `
		INSERT INTO knowledge_sources (kind, project_id, url, ref, dir, commit, update_commit, skipped, checked_at, error)
		VALUES ($1, NULLIF($2::bigint, 0), $3, $4, $5, $6, $7, coalesce($8::text[], '{}'), $9, $10) RETURNING id, created_at`,
		v.Kind, v.ProjectID, v.URL, v.Ref, v.Dir, v.Commit, v.Update, v.Skipped, v.CheckedAt, v.Error).Scan(&v.ID, &v.CreatedAt),
		"source "+v.URL)
}

func (s *Store) UpdateSource(ctx context.Context, v knowledge.Source) error {
	tag, err := s.q(ctx).Exec(ctx, `
		UPDATE knowledge_sources SET project_id = NULLIF($2::bigint, 0), commit = $3, update_commit = $4,
			skipped = coalesce($5::text[], '{}'), checked_at = $6, error = $7 WHERE id = $1`,
		v.ID, v.ProjectID, v.Commit, v.Update, v.Skipped, v.CheckedAt, v.Error)
	return affected(tag, refused(err, "source "+v.URL), "source", v.ID)
}

func (s *Store) DeleteSource(ctx context.Context, id int64) error {
	return s.InTx(ctx, func(ctx context.Context) error {
		if _, err := s.q(ctx).Exec(ctx, `
			UPDATE knowledge_versions SET current = false
			WHERE item_id IN (SELECT id FROM knowledge_items WHERE source_id = $1)`, id); err != nil {
			return err
		}
		if err := s.prune(ctx, `item_id IN (SELECT id FROM knowledge_items WHERE source_id = $1)`, id); err != nil {
			return err
		}
		tag, err := s.q(ctx).Exec(ctx, `DELETE FROM knowledge_sources WHERE id = $1`, id)
		return affected(tag, err, "source", id)
	})
}

// prune deletes the versions of those where picks that no item is and no
// run got.
func (s *Store) prune(ctx context.Context, where string, arg any) error {
	_, err := s.q(ctx).Exec(ctx, `
		DELETE FROM knowledge_versions v WHERE `+where+` AND NOT current
			AND NOT EXISTS (SELECT 1 FROM run_knowledge r WHERE r.version_id = v.id)`, arg)
	return err
}

const itemsQuery = `
	SELECT i.id, i.kind, coalesce(i.source_id, 0), coalesce(i.project_id, s.project_id, 0), i.path,
		coalesce(v.name, ''), coalesce(v.description, ''), coalesce(v.id, 0), coalesce(v.hash, ''), coalesce(v.commit, ''),
		coalesce(v.size, 0), coalesce(v.created_at, now())
	FROM knowledge_items i
	LEFT JOIN knowledge_sources s ON s.id = i.source_id
	LEFT JOIN knowledge_versions v ON v.item_id = i.id AND v.current`

func scanItem(r pgx.CollectableRow) (i knowledge.Item, err error) {
	err = r.Scan(&i.ID, &i.Kind, &i.SourceID, &i.ProjectID, &i.Path, &i.Name, &i.Description, &i.VersionID, &i.Hash, &i.Commit, &i.Size, &i.UpdatedAt)
	return i, err
}

func (s *Store) ListItems(ctx context.Context) ([]knowledge.Item, error) {
	rows, err := s.q(ctx).Query(ctx, itemsQuery+` ORDER BY i.source_id NULLS FIRST, i.path, v.name, i.id`)
	return all(rows, err, scanItem)
}

func (s *Store) GetItem(ctx context.Context, id int64) (knowledge.Item, error) {
	rows, err := s.q(ctx).Query(ctx, itemsQuery+` WHERE i.id = $1`, id)
	return one(rows, err, scanItem, "item", id)
}

func (s *Store) CreateItem(ctx context.Context, i *knowledge.Item) error {
	return refused(s.q(ctx).QueryRow(ctx, `
		INSERT INTO knowledge_items (kind, source_id, project_id, path)
		VALUES ($1, NULLIF($2::bigint, 0), NULLIF($3::bigint, 0), $4) RETURNING id`,
		i.Kind, i.SourceID, i.ProjectID, i.Path).Scan(&i.ID), "item "+i.Name)
}

func (s *Store) ShareItem(ctx context.Context, id int64) error {
	tag, err := s.q(ctx).Exec(ctx, `UPDATE knowledge_items SET project_id = NULL WHERE id = $1`, id)
	return affected(tag, err, "item", id)
}

func (s *Store) DeleteItem(ctx context.Context, id int64) error {
	return s.InTx(ctx, func(ctx context.Context) error {
		if _, err := s.q(ctx).Exec(ctx, `UPDATE knowledge_versions SET current = false WHERE item_id = $1`, id); err != nil {
			return err
		}
		if err := s.prune(ctx, `item_id = $1`, id); err != nil {
			return err
		}
		tag, err := s.q(ctx).Exec(ctx, `DELETE FROM knowledge_items WHERE id = $1`, id)
		return affected(tag, err, "item", id)
	})
}

func (s *Store) PutVersion(ctx context.Context, itemID int64, commit string, c knowledge.Content) error {
	return s.InTx(ctx, func(ctx context.Context) error {
		q := s.q(ctx)
		if _, err := q.Exec(ctx, `UPDATE knowledge_versions SET current = false WHERE item_id = $1 AND current`, itemID); err != nil {
			return err
		}
		if err := s.prune(ctx, `item_id = $1`, itemID); err != nil {
			return err
		}
		var id int64
		err := q.QueryRow(ctx, `
			INSERT INTO knowledge_versions (item_id, kind, name, description, commit, hash, size)
			SELECT id, kind, $2, $3, $4, $5, $6 FROM knowledge_items WHERE id = $1 RETURNING id`,
			itemID, c.Name, c.Description, commit, c.Hash(), c.Size()).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("item %d: %w", itemID, core.ErrNotFound)
		}
		if err != nil {
			return refused(err, "item "+c.Name)
		}
		for _, f := range c.Files {
			if _, err := q.Exec(ctx, `INSERT INTO knowledge_files (version_id, path, data, executable) VALUES ($1, $2, coalesce($3::bytea, ''), $4)`,
				id, f.Path, f.Data, f.Executable); err != nil {
				return refused(err, "file "+f.Path)
			}
		}
		return nil
	})
}

func (s *Store) Files(ctx context.Context, versionID int64) ([]knowledge.File, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT path, data, executable FROM knowledge_files WHERE version_id = $1 ORDER BY path COLLATE "C"`, versionID)
	return all(rows, err, func(r pgx.CollectableRow) (f knowledge.File, err error) {
		err = r.Scan(&f.Path, &f.Data, &f.Executable)
		return f, err
	})
}

func (s *Store) ListAssignments(ctx context.Context) ([]knowledge.Assignment, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT id, coalesce(item_id, 0), coalesce(source_id, 0), coalesce(persona, ''), coalesce(project_id, 0), always
		FROM knowledge_assignments ORDER BY id`)
	return all(rows, err, func(r pgx.CollectableRow) (a knowledge.Assignment, err error) {
		err = r.Scan(&a.ID, &a.ItemID, &a.SourceID, &a.Persona, &a.ProjectID, &a.Always)
		return a, err
	})
}

func (s *Store) PutAssignment(ctx context.Context, a *knowledge.Assignment) error {
	return refused(s.q(ctx).QueryRow(ctx, `
		INSERT INTO knowledge_assignments (item_id, source_id, persona, project_id, always)
		VALUES (NULLIF($1::bigint, 0), NULLIF($2::bigint, 0), NULLIF($3::text, ''), NULLIF($4::bigint, 0), $5)
		ON CONFLICT ON CONSTRAINT knowledge_assignment DO UPDATE SET always = $5 RETURNING id`,
		a.ItemID, a.SourceID, a.Persona, a.ProjectID, a.Always).Scan(&a.ID), "assignment")
}

func (s *Store) DeleteAssignment(ctx context.Context, id int64) error {
	tag, err := s.q(ctx).Exec(ctx, `DELETE FROM knowledge_assignments WHERE id = $1`, id)
	return affected(tag, err, "assignment", id)
}

func (s *Store) PutGiven(ctx context.Context, runID int64, given []knowledge.Given) error {
	return s.InTx(ctx, func(ctx context.Context) error {
		if _, err := s.q(ctx).Exec(ctx, `DELETE FROM run_knowledge WHERE run_id = $1`, runID); err != nil {
			return err
		}
		for _, g := range given {
			if _, err := s.q(ctx).Exec(ctx, `INSERT INTO run_knowledge (run_id, path, version_id, always) VALUES ($1, $2, $3, $4)`,
				runID, g.Path, g.VersionID, g.Always); err != nil {
				return refused(err, g.Path)
			}
		}
		return nil
	})
}

func (s *Store) ListGiven(ctx context.Context, runID int64) ([]knowledge.Given, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT v.id, v.kind, v.name, v.description, r.path, v.commit, v.hash, r.always, v.size
		FROM run_knowledge r JOIN knowledge_versions v ON v.id = r.version_id
		WHERE r.run_id = $1 ORDER BY r.path COLLATE "C"`, runID)
	return all(rows, err, func(r pgx.CollectableRow) (g knowledge.Given, err error) {
		err = r.Scan(&g.VersionID, &g.Kind, &g.Name, &g.Description, &g.Path, &g.Commit, &g.Hash, &g.Always, &g.Size)
		return g, err
	})
}
