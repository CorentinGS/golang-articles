package links

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// NormalizeURL returns the form of a link URL that Linkdrop stores:
// surrounding whitespace trimmed, scheme and host in lowercase.
// It accepts only absolute http and https URLs that name a host.
func NormalizeURL(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return "", err
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("scheme %q: want http or https", u.Scheme)
	}
	if u.Host == "" {
		return "", errors.New("missing host")
	}
	u.Host = strings.ToLower(u.Host)
	return u.String(), nil
}
