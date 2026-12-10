package links

import (
	"errors"
	"testing"
)

func TestNormalizeURL(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr bool
	}{
		{name: "https URL", raw: "https://example.com", want: "https://example.com"},
		{name: "plain text", raw: "not-a-url", wantErr: true},
		{name: "missing host", raw: "https://", wantErr: true},
		{name: "surrounding whitespace", raw: "  https://example.com\n", want: "https://example.com"},
		{name: "uppercase scheme and host", raw: "HTTPS://Example.COM/Path", want: "https://example.com/Path"},
		{name: "ftp scheme", raw: "ftp://example.com", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeURL(tt.raw)
			if tt.wantErr {
				if !errors.Is(err, ErrInvalidURL) {
					t.Fatalf("NormalizeURL(%q) = %q, %v; want ErrInvalidURL", tt.raw, got, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("NormalizeURL(%q) returned error: %v", tt.raw, err)
			}
			if got != tt.want {
				t.Errorf("NormalizeURL(%q) = %q; want %q", tt.raw, got, tt.want)
			}
		})
	}
}
