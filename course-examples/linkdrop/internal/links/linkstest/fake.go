// Package linkstest provides test helpers for code that depends on links.Store.
package linkstest

import (
	"context"
	"time"

	"example.com/linkdrop/internal/links"
)

// FakeStore keeps links in memory. It refuses a URL it already holds
// and lists links newest first.
type FakeStore struct {
	links []links.Link
}

func (f *FakeStore) Create(_ context.Context, url, note string) (links.Link, error) {
	for _, l := range f.links {
		if l.URL == url {
			return links.Link{}, links.ErrDuplicateURL
		}
	}
	l := links.Link{ID: int64(len(f.links) + 1), URL: url, Note: note, CreatedAt: time.Now()}
	f.links = append(f.links, l)
	return l, nil
}

// List returns the saved links, newest first.
func (f *FakeStore) List(context.Context) ([]links.Link, error) {
	var out []links.Link // nil when empty, like the Postgres store
	for i := len(f.links) - 1; i >= 0; i-- {
		out = append(out, f.links[i])
	}
	return out, nil
}
