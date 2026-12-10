package linkstest

import (
	"errors"
	"testing"

	"example.com/linkdrop/internal/links"
)

// RunStoreContract checks the behavior every links.Store must have.
// The fake runs it to prove it keeps its claims; the Postgres store
// runs it to prove those claims were true.
//
// newStore must return an empty store each time it is called.
func RunStoreContract(t *testing.T, newStore func(t *testing.T) links.Store) {
	t.Run("Create returns the saved link", func(t *testing.T) {
		s := newStore(t)

		got, err := s.Create(t.Context(), "https://example.com", "read later")
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if got.ID == 0 || got.URL != "https://example.com" || got.Note != "read later" || got.CreatedAt.IsZero() {
			t.Errorf("Create returned %+v; want ID, URL, note and creation time set", got)
		}
	})

	t.Run("Create refuses a URL the store already holds", func(t *testing.T) {
		s := newStore(t)
		if _, err := s.Create(t.Context(), "https://example.com", "first"); err != nil {
			t.Fatalf("first Create: %v", err)
		}

		_, err := s.Create(t.Context(), "https://example.com", "second")
		if !errors.Is(err, links.ErrDuplicateURL) {
			t.Errorf("second Create error = %v; want ErrDuplicateURL", err)
		}
	})

	t.Run("List returns links newest first", func(t *testing.T) {
		s := newStore(t)
		for _, u := range []string{"https://example.com/first", "https://example.com/second"} {
			if _, err := s.Create(t.Context(), u, ""); err != nil {
				t.Fatalf("Create(%q): %v", u, err)
			}
		}

		got, err := s.List(t.Context())
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if len(got) != 2 || got[0].URL != "https://example.com/second" || got[1].URL != "https://example.com/first" {
			t.Errorf("List = %+v; want second, then first", got)
		}
	})

	t.Run("List on an empty store returns no links", func(t *testing.T) {
		got, err := newStore(t).List(t.Context())
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if len(got) != 0 {
			t.Errorf("List = %+v; want no links", got)
		}
	})
}
