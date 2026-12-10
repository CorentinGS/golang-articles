package pgstore_test

import (
	"testing"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"example.com/linkdrop/internal/links"
	"example.com/linkdrop/internal/links/linkstest"
	"example.com/linkdrop/internal/pgstore"
)

// startPostgres starts a disposable Postgres and returns its connection
// string. The container is removed when the test ends.
func startPostgres(t *testing.T) string {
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
	return dsn
}

func TestOpen_ReachesPostgres(t *testing.T) {
	db, err := pgstore.Open(t.Context(), startPostgres(t))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { db.Close() })
}

func TestStore(t *testing.T) {
	db, err := pgstore.Open(t.Context(), startPostgres(t))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if err := pgstore.Migrate(t.Context(), db); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	linkstest.RunStoreContract(t, func(t *testing.T) links.Store {
		if _, err := db.ExecContext(t.Context(), "TRUNCATE links"); err != nil {
			t.Fatalf("empty the links table: %v", err)
		}
		return pgstore.New(db)
	})
}
