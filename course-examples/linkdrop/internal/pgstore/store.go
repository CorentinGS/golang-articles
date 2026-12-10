package pgstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"example.com/linkdrop/internal/links"
)

// uniqueViolation is the Postgres error code for a broken UNIQUE constraint.
const uniqueViolation = "23505"

// Store is a links.Store backed by Postgres.
// It translates Postgres errors into the links vocabulary.
type Store struct {
	db *sql.DB
}

func New(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Create(ctx context.Context, url, note string) (links.Link, error) {
	var l links.Link
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO links (url, note) VALUES ($1, $2)
		RETURNING id, url, note, created_at`, url, note,
	).Scan(&l.ID, &l.URL, &l.Note, &l.CreatedAt)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
		return links.Link{}, links.ErrDuplicateURL
	}
	if err != nil {
		return links.Link{}, fmt.Errorf("insert link: %w", err)
	}
	return l, nil
}

func (s *Store) List(ctx context.Context) ([]links.Link, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, url, note, created_at FROM links
		ORDER BY created_at DESC, id DESC`)
	if err != nil {
		return nil, fmt.Errorf("list links: %w", err)
	}
	defer rows.Close()

	var out []links.Link
	for rows.Next() {
		var l links.Link
		if err := rows.Scan(&l.ID, &l.URL, &l.Note, &l.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan link: %w", err)
		}
		out = append(out, l)
	}
	return out, rows.Err()
}
