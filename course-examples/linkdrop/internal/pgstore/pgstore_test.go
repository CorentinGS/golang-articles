package pgstore_test

import (
	"context"
	"database/sql"
	"flag"
	"log"
	"testing"

	"example.com/linkdrop/internal/links"
	"example.com/linkdrop/internal/links/linkstest"
	"example.com/linkdrop/internal/pgstore"
	"example.com/linkdrop/internal/pgstore/pgtest"
)

// testDB is shared by every test in this package. It stays nil with -short.
var testDB *sql.DB

func TestMain(m *testing.M) {
	flag.Parse() // testing.Short reads the -short flag
	if !testing.Short() {
		db, stop, err := pgtest.Start(context.Background())
		if err != nil {
			log.Fatal(err)
		}
		defer stop()
		testDB = db
	}
	m.Run()
}

func TestStore(t *testing.T) {
	if testDB == nil {
		t.Skip("needs Postgres; skipped with -short")
	}
	linkstest.RunStoreContract(t, func(t *testing.T) links.Store {
		pgtest.Reset(t, testDB)
		return pgstore.New(testDB)
	})
}
