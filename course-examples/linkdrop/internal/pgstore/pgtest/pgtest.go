// Package pgtest starts a disposable Postgres database for a test package.
package pgtest

import (
	"context"
	"database/sql"
	"fmt"
	"testing"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"example.com/linkdrop/internal/pgstore"
)

// Start starts a Postgres container, creates the schema and returns an
// open connection. Call it once from TestMain, and call stop when the
// tests are done. If the test binary dies first, Ryuk removes the container.
func Start(ctx context.Context) (db *sql.DB, stop func(), err error) {
	ctr, err := postgres.Run(ctx, "postgres:18-alpine",
		postgres.WithDatabase("linkdrop"),
		postgres.WithUsername("linkdrop"),
		postgres.WithPassword("linkdrop"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		_ = testcontainers.TerminateContainer(ctr)
		return nil, nil, fmt.Errorf("start postgres: %w", err)
	}
	stopContainer := func() { _ = testcontainers.TerminateContainer(ctr) }

	dsn, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		stopContainer()
		return nil, nil, fmt.Errorf("connection string: %w", err)
	}
	db, err = pgstore.Open(ctx, dsn)
	if err != nil {
		stopContainer()
		return nil, nil, fmt.Errorf("open: %w", err)
	}
	if err := pgstore.Migrate(ctx, db); err != nil {
		db.Close()
		stopContainer()
		return nil, nil, fmt.Errorf("migrate: %w", err)
	}
	return db, func() { db.Close(); stopContainer() }, nil
}

// Reset empties every table, so the calling test starts from a clean
// database. Tests that share one database must not run in parallel.
func Reset(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.ExecContext(t.Context(), "TRUNCATE links"); err != nil {
		t.Fatalf("reset database: %v", err)
	}
}
