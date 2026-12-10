package linkstest_test

import (
	"testing"

	"example.com/linkdrop/internal/links"
	"example.com/linkdrop/internal/links/linkstest"
)

func TestFakeStore(t *testing.T) {
	linkstest.RunStoreContract(t, func(*testing.T) links.Store {
		return &linkstest.FakeStore{}
	})
}
