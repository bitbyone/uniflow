package postgres

import "context"

// Raw reads one row of a query, in the transaction ctx holds.
func Raw(s *Store, ctx context.Context, sql string, dest ...any) error {
	return s.q(ctx).QueryRow(ctx, sql).Scan(dest...)
}
