package links

import "testing"

func TestValidateURL_AcceptsHTTPS(t *testing.T) {
	err := ValidateURL("https://example.com")
	if err != nil {
		t.Errorf("ValidateURL(%q) = %v; want nil", "https://example.com", err)
	}
}

func TestValidateURL_RejectsPlainText(t *testing.T) {
	err := ValidateURL("not-a-url")
	if err == nil {
		t.Errorf("ValidateURL(%q) = nil; want an error", "not-a-url")
	}
}

func TestValidateURL_RejectsMissingHost(t *testing.T) {
	err := ValidateURL("https://")
	if err == nil {
		t.Errorf("ValidateURL(%q) = nil; want an error", "https://")
	}
}
