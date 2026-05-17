package pagination

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Post is one list item returned by pagination queries.
type Post struct {
	ID        int64
	Title     string
	CreatedAt time.Time
}

// Page is one keyset page plus the cursor for the next page.
type Page struct {
	Items      []Post
	NextCursor *Cursor
	Elapsed    time.Duration
}

// ListOffset reads a page using LIMIT/OFFSET.
func ListOffset(ctx context.Context, pool *pgxpool.Pool, limit int, offset int) (Page, error) {
	if limit <= 0 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	start := time.Now()
	rows, err := pool.Query(ctx, `
SELECT id, title, created_at
FROM keyset_lab_posts
WHERE status = 'published'
ORDER BY created_at DESC, id DESC
LIMIT $1 OFFSET $2
`, limit, offset)
	if err != nil {
		return Page{}, fmt.Errorf("list offset: %w", err)
	}
	defer rows.Close()

	items, err := scanPosts(rows)
	if err != nil {
		return Page{}, err
	}
	return Page{Items: items, Elapsed: time.Since(start)}, nil
}

// ListKeyset reads a page using a composite (created_at, id) cursor.
func ListKeyset(ctx context.Context, pool *pgxpool.Pool, limit int, cursor *Cursor) (Page, error) {
	if limit <= 0 {
		limit = 20
	}

	start := time.Now()
	var (
		rows pgx.Rows
		err  error
	)
	if cursor == nil {
		rows, err = pool.Query(ctx, `
SELECT id, title, created_at
FROM keyset_lab_posts
WHERE status = 'published'
ORDER BY created_at DESC, id DESC
LIMIT $1
`, limit)
	} else {
		rows, err = pool.Query(ctx, `
SELECT id, title, created_at
FROM keyset_lab_posts
WHERE status = 'published'
  AND (created_at, id) < ($1, $2)
ORDER BY created_at DESC, id DESC
LIMIT $3
`, cursor.CreatedAt, cursor.ID, limit)
	}
	if err != nil {
		return Page{}, fmt.Errorf("list keyset: %w", err)
	}
	defer rows.Close()

	items, err := scanPosts(rows)
	if err != nil {
		return Page{}, err
	}

	var next *Cursor
	if len(items) > 0 {
		last := items[len(items)-1]
		next = &Cursor{CreatedAt: last.CreatedAt, ID: last.ID}
	}
	return Page{Items: items, NextCursor: next, Elapsed: time.Since(start)}, nil
}

// CursorAtOffset builds a cursor at a given depth so the demo can compare shapes.
func CursorAtOffset(ctx context.Context, pool *pgxpool.Pool, offset int) (Cursor, error) {
	if offset < 0 {
		offset = 0
	}

	var cursor Cursor
	if err := pool.QueryRow(ctx, `
SELECT created_at, id
FROM keyset_lab_posts
WHERE status = 'published'
ORDER BY created_at DESC, id DESC
LIMIT 1 OFFSET $1
`, offset).Scan(&cursor.CreatedAt, &cursor.ID); err != nil {
		return Cursor{}, fmt.Errorf("cursor at offset: %w", err)
	}
	return cursor, nil
}

func scanPosts(rows pgx.Rows) ([]Post, error) {
	var items []Post
	for rows.Next() {
		var item Post
		if err := rows.Scan(&item.ID, &item.Title, &item.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan post: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate posts: %w", err)
	}
	return items, nil
}
