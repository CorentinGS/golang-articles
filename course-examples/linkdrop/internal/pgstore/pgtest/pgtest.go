// Package pgtest starts disposable Postgres databases for tests.
package pgtest

import (
	"database/sql"
	"testing"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"example.com/linkdrop/internal/pgstore"
)

// New starts a Postgres container, creates the schema and returns an
// open connection. The container is removed when the test ends.
// With -short, the test is skipped instead.
func New(t *testing.T) *sql.DB {
	t.Helper()
	if testing.Short() {
		t.Skip("starts a Postgres container; skipped with -short")
	}

	ctr, err := postgres.Run(t.Context(), "postgres:18-alpine",
		postgres.WithDatabase("linkdrop"),
		postgres.WithUsername("linkdrop"),
		postgres.WithPassword("linkdrop"),
		postgres.BasicWaitStrategies(),
	)
	testcontainers.CleanupContainer(t, ctr)
	if err != nil {
		t.Fatalf("start postgres: %v", err)
	}
	dsn, err := ctr.ConnectionString(t.Context(), "sslmode=disable")
	if err != nil {
		t.Fatalf("connection string: %v", err)
	}

	db, err := pgstore.Open(t.Context(), dsn)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if err := pgstore.Migrate(t.Context(), db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}
