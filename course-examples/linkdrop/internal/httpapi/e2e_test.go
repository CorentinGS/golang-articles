package httpapi_test

import (
	"context"
	"database/sql"
	"flag"
	"io"
	"log"
	"net/http"
	"strings"
	"testing"

	"example.com/linkdrop/internal/httpapi"
	"example.com/linkdrop/internal/links"
	"example.com/linkdrop/internal/pgstore"
	"example.com/linkdrop/internal/pgstore/pgtest"
)

// testDB is shared by the end-to-end tests. It stays nil with -short,
// and the handler tests that use the fake never touch it.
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

// newRealHandler wires the handler to the service and a Postgres store,
// the same way cmd/linkdrop does, on an empty database.
func newRealHandler(t *testing.T) http.Handler {
	t.Helper()
	if testDB == nil {
		t.Skip("needs Postgres; skipped with -short")
	}
	pgtest.Reset(t, testDB)
	return httpapi.NewHandler(links.NewService(pgstore.New(testDB)))
}

func TestEndToEnd_SaveThenList(t *testing.T) {
	h := newRealHandler(t)

	res := do(h, http.MethodPost, "/links", `{"url":" https://Example.com/a ","note":"first"}`)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("first POST status = %d; want %d", res.StatusCode, http.StatusCreated)
	}
	res = do(h, http.MethodPost, "/links", `{"url":"https://example.com/a","note":"again"}`)
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("second POST status = %d; want %d", res.StatusCode, http.StatusConflict)
	}

	got := decode[[]links.Link](t, do(h, http.MethodGet, "/links", ""))
	if len(got) != 1 || got[0].URL != "https://example.com/a" || got[0].Note != "first" {
		t.Errorf("GET /links = %+v; want the first link only", got)
	}
}

func TestEndToEnd_EmptyListIsAnArray(t *testing.T) {
	res := do(newRealHandler(t), http.MethodGet, "/links", "")

	body, _ := io.ReadAll(res.Body)
	if got := strings.TrimSpace(string(body)); got != "[]" {
		t.Errorf("GET /links on an empty database = %s; want []", got)
	}
}
