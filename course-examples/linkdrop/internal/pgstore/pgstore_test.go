package pgstore_test

import (
	"testing"

	"example.com/linkdrop/internal/links"
	"example.com/linkdrop/internal/links/linkstest"
	"example.com/linkdrop/internal/pgstore"
	"example.com/linkdrop/internal/pgstore/pgtest"
)

func TestStore(t *testing.T) {
	db := pgtest.New(t)

	linkstest.RunStoreContract(t, func(t *testing.T) links.Store {
		if _, err := db.ExecContext(t.Context(), "TRUNCATE links"); err != nil {
			t.Fatalf("empty the links table: %v", err)
		}
		return pgstore.New(db)
	})
}
