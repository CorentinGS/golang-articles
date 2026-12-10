package links_test

import (
	"errors"
	"testing"

	"example.com/linkdrop/internal/links"
	"example.com/linkdrop/internal/links/linkstest"
)

func TestService_CreateStoresNormalizedURL(t *testing.T) {
	store := &linkstest.FakeStore{}
	svc := links.NewService(store)

	got, err := svc.Create(t.Context(), "  HTTPS://Example.com\n", "read later")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if got.URL != "https://example.com" {
		t.Errorf("Create returned URL %q; want %q", got.URL, "https://example.com")
	}
	saved, _ := store.List(t.Context())
	if len(saved) != 1 || saved[0].URL != "https://example.com" {
		t.Errorf("store holds %+v; want one link with URL %q", saved, "https://example.com")
	}
}

func TestService_CreateRejectsInvalidURL(t *testing.T) {
	store := &linkstest.FakeStore{}
	svc := links.NewService(store)

	if _, err := svc.Create(t.Context(), "not-a-url", ""); err == nil {
		t.Fatal(`Create("not-a-url") returned nil error; want an error`)
	}
	if saved, _ := store.List(t.Context()); len(saved) != 0 {
		t.Errorf("store holds %d links; want 0", len(saved))
	}
}

func TestService_CreateRejectsSameLinkSpelledTwice(t *testing.T) {
	svc := links.NewService(&linkstest.FakeStore{})

	if _, err := svc.Create(t.Context(), "https://example.com", "first"); err != nil {
		t.Fatalf("first Create: %v", err)
	}
	_, err := svc.Create(t.Context(), " https://EXAMPLE.com ", "second")
	if !errors.Is(err, links.ErrDuplicateURL) {
		t.Errorf("second Create error = %v; want ErrDuplicateURL", err)
	}
}
