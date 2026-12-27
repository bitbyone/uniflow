package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/bitbyone/uniflow/internal/server/core/blocks"
)

func (s *Store) ListBlocks(ctx context.Context) ([]blocks.Block, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT id, kind, coalesce(project_id, 0), name, text, heading, library, coalesce(item_id, 0), coalesce(source_id, 0),
			coalesce(server_id, 0), updated_at,
			ARRAY(SELECT block_id FROM block_members m WHERE m.group_id = b.id ORDER BY position),
			CASE WHEN only_some THEN ARRAY(SELECT tool FROM block_tools t WHERE t.block_id = b.id ORDER BY tool COLLATE "C") END
		FROM blocks b ORDER BY id`)
	return all(rows, err, func(r pgx.CollectableRow) (b blocks.Block, err error) {
		err = r.Scan(&b.ID, &b.Kind, &b.ProjectID, &b.Name, &b.Text, &b.Heading, &b.Library, &b.ItemID, &b.SourceID,
			&b.ServerID, &b.UpdatedAt, &b.Blocks, &b.Tools)
		if b.Kind != blocks.Group {
			b.Blocks = nil
		}
		return b, err
	})
}

func (s *Store) CreateBlock(ctx context.Context, b *blocks.Block) error {
	return s.InTx(ctx, func(ctx context.Context) error {
		if err := s.q(ctx).QueryRow(ctx, `
			INSERT INTO blocks (kind, project_id, name, text, heading, library, item_id, source_id, server_id, only_some)
			VALUES ($1, NULLIF($2::bigint, 0), $3, $4, $5, $6, NULLIF($7::bigint, 0), NULLIF($8::bigint, 0), NULLIF($9::bigint, 0), $10)
			RETURNING id, updated_at`,
			b.Kind, b.ProjectID, b.Name, b.Text, b.Heading, b.Library, b.ItemID, b.SourceID, b.ServerID, b.Tools != nil).Scan(&b.ID, &b.UpdatedAt); err != nil {
			return refused(err, "block "+b.Name)
		}
		return s.putParts(ctx, *b)
	})
}

func (s *Store) UpdateBlock(ctx context.Context, b blocks.Block) error {
	return s.InTx(ctx, func(ctx context.Context) error {
		tag, err := s.q(ctx).Exec(ctx, `
			UPDATE blocks SET name = $2, text = $3, heading = $4, library = $5, item_id = NULLIF($6::bigint, 0),
				source_id = NULLIF($7::bigint, 0), server_id = NULLIF($8::bigint, 0), only_some = $9, updated_at = now()
			WHERE id = $1`,
			b.ID, b.Name, b.Text, b.Heading, b.Library, b.ItemID, b.SourceID, b.ServerID, b.Tools != nil)
		if err := affected(tag, refused(err, "block "+b.Name), "block", b.ID); err != nil {
			return err
		}
		return s.putParts(ctx, b)
	})
}

// putParts keeps the blocks a group holds and the tools a block gives.
func (s *Store) putParts(ctx context.Context, b blocks.Block) error {
	if _, err := s.q(ctx).Exec(ctx, `DELETE FROM block_members WHERE group_id = $1`, b.ID); err != nil {
		return err
	}
	if _, err := s.q(ctx).Exec(ctx, `
		INSERT INTO block_members (group_id, position, block_id)
		SELECT $1::bigint, ord - 1, id FROM unnest($2::bigint[]) WITH ORDINALITY AS m (id, ord)`, b.ID, b.Blocks); err != nil {
		return refused(err, "group "+b.Name)
	}
	if _, err := s.q(ctx).Exec(ctx, `DELETE FROM block_tools WHERE block_id = $1`, b.ID); err != nil {
		return err
	}
	_, err := s.q(ctx).Exec(ctx, `
		INSERT INTO block_tools (block_id, server_id, tool) SELECT DISTINCT $1::bigint, $2::bigint, unnest($3::text[])`,
		b.ID, b.ServerID, b.Tools)
	return refused(err, "the tools of a block")
}

func (s *Store) ShareBlock(ctx context.Context, id int64) error {
	tag, err := s.q(ctx).Exec(ctx, `UPDATE blocks SET project_id = NULL, updated_at = now() WHERE id = $1`, id)
	return affected(tag, err, "block", id)
}

func (s *Store) DeleteBlock(ctx context.Context, id int64) error {
	tag, err := s.q(ctx).Exec(ctx, `DELETE FROM blocks WHERE id = $1`, id)
	return affected(tag, err, "block", id)
}

func (s *Store) ListLists(ctx context.Context) ([]blocks.List, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT coalesce(persona, ''), coalesce(project_id, 0), array_agg(block_id ORDER BY position)
		FROM block_lists GROUP BY persona, project_id ORDER BY coalesce(project_id, 0), coalesce(persona, '') COLLATE "C"`)
	return all(rows, err, func(r pgx.CollectableRow) (l blocks.List, err error) {
		err = r.Scan(&l.Persona, &l.ProjectID, &l.Blocks)
		return l, err
	})
}

func (s *Store) PutList(ctx context.Context, l blocks.List) error {
	return s.InTx(ctx, func(ctx context.Context) error {
		if _, err := s.q(ctx).Exec(ctx, `
			DELETE FROM block_lists WHERE persona IS NOT DISTINCT FROM NULLIF($1::text, '') AND project_id IS NOT DISTINCT FROM NULLIF($2::bigint, 0)`,
			l.Persona, l.ProjectID); err != nil {
			return err
		}
		_, err := s.q(ctx).Exec(ctx, `
			INSERT INTO block_lists (persona, project_id, position, block_id)
			SELECT NULLIF($1::text, ''), NULLIF($2::bigint, 0), ord - 1, id FROM unnest($3::bigint[]) WITH ORDINALITY AS l (id, ord)`,
			l.Persona, l.ProjectID, l.Blocks)
		return refused(err, "list")
	})
}

func (s *Store) ListOverrides(ctx context.Context) ([]blocks.Override, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT coalesce(persona, ''), coalesce(project_id, 0), block_id, off, coalesce(replacement, 0)
		FROM block_overrides ORDER BY coalesce(project_id, 0), coalesce(persona, '') COLLATE "C", block_id`)
	return all(rows, err, func(r pgx.CollectableRow) (o blocks.Override, err error) {
		err = r.Scan(&o.Persona, &o.ProjectID, &o.BlockID, &o.Off, &o.Replacement)
		return o, err
	})
}

func (s *Store) PutOverride(ctx context.Context, o blocks.Override) error {
	if !o.Off && o.Replacement == 0 {
		_, err := s.q(ctx).Exec(ctx, `
			DELETE FROM block_overrides WHERE persona IS NOT DISTINCT FROM NULLIF($1::text, '')
				AND project_id IS NOT DISTINCT FROM NULLIF($2::bigint, 0) AND block_id = $3`,
			o.Persona, o.ProjectID, o.BlockID)
		return err
	}
	_, err := s.q(ctx).Exec(ctx, `
		INSERT INTO block_overrides (persona, project_id, block_id, off, replacement)
		VALUES (NULLIF($1::text, ''), NULLIF($2::bigint, 0), $3, $4, NULLIF($5::bigint, 0))
		ON CONFLICT ON CONSTRAINT block_override DO UPDATE SET off = $4, replacement = NULLIF($5::bigint, 0)`,
		o.Persona, o.ProjectID, o.BlockID, o.Off, o.Replacement)
	return refused(err, "override")
}
