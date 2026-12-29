// Package postgres is uniflow's store: its configuration - settings,
// personas, projects, workers, tokens - and its state - threads, messages,
// questions, runs, plans (ADR 0021). Migrations are embedded and applied
// on open; a transaction travels in the context.
package postgres

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bitbyone/uniflow/internal/server/core"
	"github.com/bitbyone/uniflow/internal/server/store/sealed"
)

//go:embed migrations/*.sql
var migrations embed.FS

type Store struct {
	pool *pgxpool.Pool
	box  *sealed.Box
}

// Options are what a store needs beside its database.
type Options struct {
	// Box seals the secrets it keeps.
	Box *sealed.Box
	// Import fills the configuration's tables, once, as the migrations
	// make them: before the state is made to refer to them.
	Import func(ctx context.Context, s *Store) error
}

// importBefore is the migration the configuration is imported before.
const importBefore = 9

func Open(ctx context.Context, url string, o Options) (*Store, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("postgres: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("postgres: %w", err)
	}
	s := &Store{pool: pool, box: o.Box}
	if err := s.migrate(ctx, o.Import); err != nil {
		pool.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() { s.pool.Close() }

type querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type txKey struct{}

// q is the transaction in ctx, or the pool.
func (s *Store) q(ctx context.Context) querier {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return tx
	}
	return s.pool
}

func (s *Store) InTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return fn(ctx)
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		return fn(context.WithValue(ctx, txKey{}, tx))
	})
}

func (s *Store) migrate(ctx context.Context, imports func(ctx context.Context, s *Store) error) error {
	return s.InTx(ctx, func(ctx context.Context) error {
		q := s.q(ctx)
		// One migrating server at a time.
		if _, err := q.Exec(ctx, `SELECT pg_advisory_xact_lock(7001)`); err != nil {
			return err
		}
		if _, err := q.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (version int PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
			return err
		}
		var current int
		if err := q.QueryRow(ctx, `SELECT coalesce(max(version), 0) FROM schema_migrations`).Scan(&current); err != nil {
			return err
		}
		names, err := fs.Glob(migrations, "migrations/*.sql")
		if err != nil {
			return err
		}
		slices.Sort(names)
		for _, name := range names {
			base := strings.TrimPrefix(name, "migrations/")
			version, err := strconv.Atoi(strings.SplitN(base, "_", 2)[0])
			if err != nil {
				return fmt.Errorf("migration %s: no number", base)
			}
			if version <= current {
				continue
			}
			if version == importBefore && imports != nil {
				if err := imports(ctx, s); err != nil {
					return fmt.Errorf("importing the configuration: %w", err)
				}
			}
			if err := s.apply(ctx, name, version); err != nil {
				return err
			}
		}
		return nil
	})
}

// apply runs one migration and notes it done.
func (s *Store) apply(ctx context.Context, name string, version int) error {
	sql, err := migrations.ReadFile(name)
	if err != nil {
		return err
	}
	if _, err := s.q(ctx).Exec(ctx, string(sql)); err != nil {
		return fmt.Errorf("migration %s: %w", strings.TrimPrefix(name, "migrations/"), err)
	}
	_, err = s.q(ctx).Exec(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, version)
	return err
}

// one reads a single row, saying what was not found.
func one[T any](rows pgx.Rows, err error, scan func(pgx.CollectableRow) (T, error), what string, key any) (T, error) {
	if err != nil {
		var zero T
		return zero, err
	}
	v, err := pgx.CollectExactlyOneRow(rows, func(r pgx.CollectableRow) (T, error) { return scan(r) })
	if errors.Is(err, pgx.ErrNoRows) {
		return v, fmt.Errorf("%s %v: %w", what, key, core.ErrNotFound)
	}
	return v, err
}

func all[T any](rows pgx.Rows, err error, scan func(pgx.CollectableRow) (T, error)) ([]T, error) {
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (T, error) { return scan(r) })
}

// affected turns an update of no row into not found.
func affected(tag pgconn.CommandTag, err error, what string, key any) error {
	if err == nil && tag.RowsAffected() == 0 {
		return fmt.Errorf("%s %v: %w", what, key, core.ErrNotFound)
	}
	return err
}
