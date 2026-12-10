package httpapi_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"example.com/linkdrop/internal/httpapi"
	"example.com/linkdrop/internal/links"
	"example.com/linkdrop/internal/pgstore"
	"example.com/linkdrop/internal/pgstore/pgtest"
)

// newRealHandler wires the handler to the service and a Postgres store,
// the same way cmd/linkdrop does.
func newRealHandler(t *testing.T) http.Handler {
	t.Helper()
	return httpapi.NewHandler(links.NewService(pgstore.New(pgtest.New(t))))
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
