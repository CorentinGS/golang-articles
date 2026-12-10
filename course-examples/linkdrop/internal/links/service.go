package links

import (
	"context"
	"errors"
)

// ErrDuplicateURL means the store already holds a link with this URL.
var ErrDuplicateURL = errors.New("duplicate URL")

// Store is what the service needs from storage.
type Store interface {
	Create(ctx context.Context, url, note string) (Link, error)
	List(ctx context.Context) ([]Link, error)
}

// Service applies Linkdrop's rules before anything reaches the store.
type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

// Create normalizes the URL and saves the link.
func (s *Service) Create(ctx context.Context, rawURL, note string) (Link, error) {
	u, err := NormalizeURL(rawURL)
	if err != nil {
		return Link{}, err
	}
	return s.store.Create(ctx, u, note)
}

// List returns every saved link, newest first.
func (s *Service) List(ctx context.Context) ([]Link, error) {
	return s.store.List(ctx)
}
