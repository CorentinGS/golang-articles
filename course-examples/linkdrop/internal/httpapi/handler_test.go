package httpapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/linkdrop/internal/httpapi"
	"example.com/linkdrop/internal/links"
	"example.com/linkdrop/internal/links/linkstest"
)

func newHandler(store links.Store) http.Handler {
	return httpapi.NewHandler(links.NewService(store))
}

// do sends one request to h in process and returns the response.
func do(h http.Handler, method, path, body string) *http.Response {
	var r io.Reader
	if body != "" {
		r = strings.NewReader(body)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, r))
	return rec.Result()
}

// decode reads a JSON response body into a T, or fails the test.
func decode[T any](t *testing.T, res *http.Response) T {
	t.Helper()
	var v T
	if err := json.NewDecoder(res.Body).Decode(&v); err != nil {
		t.Fatalf("decode %s response: %v", res.Status, err)
	}
	return v
}

func TestCreateLink_Returns201WithTheLink(t *testing.T) {
	h := newHandler(&linkstest.FakeStore{})

	res := do(h, http.MethodPost, "/links", `{"url":"https://example.com","note":"read later"}`)

	if res.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d; want %d", res.StatusCode, http.StatusCreated)
	}
	if ct := res.Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q; want application/json", ct)
	}
	got := decode[links.Link](t, res)
	if got.ID == 0 || got.URL != "https://example.com" || got.Note != "read later" {
		t.Errorf("body = %+v; want the saved link", got)
	}
}

func TestCreateLink_Returns400ForBadInput(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "empty body", body: ""},
		{name: "malformed JSON", body: `{"url":`},
		{name: "missing url", body: `{"note":"no url"}`},
		{name: "ftp URL", body: `{"url":"ftp://example.com"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := do(newHandler(&linkstest.FakeStore{}), http.MethodPost, "/links", tt.body)

			if res.StatusCode != http.StatusBadRequest {
				t.Fatalf("status = %d; want %d", res.StatusCode, http.StatusBadRequest)
			}
			if got := decode[map[string]string](t, res); got["error"] == "" {
				t.Errorf("body = %v; want an error message", got)
			}
		})
	}
}

func TestCreateLink_Returns409ForDuplicate(t *testing.T) {
	h := newHandler(&linkstest.FakeStore{})
	do(h, http.MethodPost, "/links", `{"url":"https://example.com"}`)

	res := do(h, http.MethodPost, "/links", `{"url":"https://EXAMPLE.com"}`)

	if res.StatusCode != http.StatusConflict {
		t.Fatalf("status = %d; want %d", res.StatusCode, http.StatusConflict)
	}
}

// brokenStore fails every call, like a database that went away.
type brokenStore struct{}

func (brokenStore) Create(context.Context, string, string) (links.Link, error) {
	return links.Link{}, errors.New("dial tcp 10.0.0.7:5432: connection refused")
}

func TestCreateLink_HidesStorageErrors(t *testing.T) {
	res := do(newHandler(brokenStore{}), http.MethodPost, "/links", `{"url":"https://example.com"}`)

	if res.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d; want %d", res.StatusCode, http.StatusInternalServerError)
	}
	if got := decode[map[string]string](t, res); strings.Contains(got["error"], "5432") {
		t.Errorf("body leaks storage details: %q", got["error"])
	}
}

func TestListLinks_ReturnsNewestFirst(t *testing.T) {
	h := newHandler(&linkstest.FakeStore{})
	do(h, http.MethodPost, "/links", `{"url":"https://example.com/first"}`)
	do(h, http.MethodPost, "/links", `{"url":"https://example.com/second"}`)

	res := do(h, http.MethodGet, "/links", "")

	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d; want %d", res.StatusCode, http.StatusOK)
	}
	got := decode[[]links.Link](t, res)
	if len(got) != 2 || got[0].URL != "https://example.com/second" {
		t.Errorf("links = %+v; want second, then first", got)
	}
}

func (brokenStore) List(context.Context) ([]links.Link, error) {
	return nil, errors.New("dial tcp 10.0.0.7:5432: connection refused")
}

func TestListLinks_EmptyIsAnArray(t *testing.T) {
	res := do(newHandler(&linkstest.FakeStore{}), http.MethodGet, "/links", "")

	body, _ := io.ReadAll(res.Body)
	if got := strings.TrimSpace(string(body)); got != "[]" {
		t.Errorf("GET /links on an empty store = %s; want []", got)
	}
}
