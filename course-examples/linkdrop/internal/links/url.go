package links

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// ErrInvalidURL means Linkdrop cannot save this URL.
var ErrInvalidURL = errors.New("invalid URL")

// NormalizeURL returns the form of a link URL that Linkdrop stores:
// surrounding whitespace trimmed, scheme and host in lowercase.
// It accepts only absolute http and https URLs that name a host.
func NormalizeURL(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidURL, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("%w: scheme %q, want http or https", ErrInvalidURL, u.Scheme)
	}
	if u.Host == "" {
		return "", fmt.Errorf("%w: missing host", ErrInvalidURL)
	}
	u.Host = strings.ToLower(u.Host)
	return u.String(), nil
}
