package links

import (
	"context"
	"errors"
	"testing"
	"time"
)

// fakeStore keeps links in memory, in the order they were saved.
// It refuses a URL it already holds.
type fakeStore struct {
	links []Link
}

func (f *fakeStore) Create(_ context.Context, url, note string) (Link, error) {
	for _, l := range f.links {
		if l.URL == url {
			return Link{}, ErrDuplicateURL
		}
	}
	l := Link{ID: int64(len(f.links) + 1), URL: url, Note: note, CreatedAt: time.Now()}
	f.links = append(f.links, l)
	return l, nil
}

func TestService_CreateStoresNormalizedURL(t *testing.T) {
	store := &fakeStore{}
	svc := NewService(store)

	got, err := svc.Create(t.Context(), "  HTTPS://Example.com\n", "read later")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if got.URL != "https://example.com" {
		t.Errorf("Create returned URL %q; want %q", got.URL, "https://example.com")
	}
	if len(store.links) != 1 || store.links[0].URL != "https://example.com" {
		t.Errorf("store holds %+v; want one link with URL %q", store.links, "https://example.com")
	}
}

func TestService_CreateRejectsInvalidURL(t *testing.T) {
	store := &fakeStore{}
	svc := NewService(store)

	if _, err := svc.Create(t.Context(), "not-a-url", ""); err == nil {
		t.Fatal(`Create("not-a-url") returned nil error; want an error`)
	}
	if len(store.links) != 0 {
		t.Errorf("store holds %d links; want 0", len(store.links))
	}
}

func TestService_CreateRejectsSameLinkSpelledTwice(t *testing.T) {
	svc := NewService(&fakeStore{})

	if _, err := svc.Create(t.Context(), "https://example.com", "first"); err != nil {
		t.Fatalf("first Create: %v", err)
	}
	_, err := svc.Create(t.Context(), " https://EXAMPLE.com ", "second")
	if !errors.Is(err, ErrDuplicateURL) {
		t.Errorf("second Create error = %v; want ErrDuplicateURL", err)
	}
}
