package lab

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

const DefaultRows = 30000

// Reset recreates the posts table and inserts deterministic test data.
func Reset(ctx context.Context, pool *pgxpool.Pool, rows int) error {
	if rows <= 0 {
		rows = DefaultRows
	}

	statements := []struct {
		sql  string
		args []any
	}{
		{sql: `DROP TABLE IF EXISTS keyset_lab_posts`},
		{sql: `CREATE TABLE keyset_lab_posts (
    id         BIGSERIAL PRIMARY KEY,
    title      TEXT NOT NULL,
    status     TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL
)`},
		{sql: `CREATE INDEX keyset_lab_posts_created_id_idx
ON keyset_lab_posts (created_at DESC, id DESC)`},
		{
			sql: `INSERT INTO keyset_lab_posts (title, status, created_at)
SELECT
    'post-' || gs::text,
    'published',
    now() - (gs::text || ' seconds')::interval
FROM generate_series(1, $1::int) AS gs`,
			args: []any{rows},
		},
	}

	for _, stmt := range statements {
		if _, err := pool.Exec(ctx, stmt.sql, stmt.args...); err != nil {
			return fmt.Errorf("reset schema: %w", err)
		}
	}
	return nil
}

// CountPosts returns the number of rows in the lab table.
func CountPosts(ctx context.Context, pool *pgxpool.Pool) (int64, error) {
	var count int64
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM keyset_lab_posts`).Scan(&count); err != nil {
		return 0, fmt.Errorf("count posts: %w", err)
	}
	return count, nil
}
