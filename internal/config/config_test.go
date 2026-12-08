package config

import "testing"

func TestParseOrigin(t *testing.T) {
	t.Parallel()
	if got, err := parseOrigin("https://app.example.com/"); err != nil || got != "https://app.example.com" {
		t.Errorf("parseOrigin = %q, %v", got, err)
	}
	for _, bad := range []string{"app.example.com", "https://app.example.com/x", "ftp://a.b", "https://u:p@a.b"} {
		if _, err := parseOrigin(bad); err == nil {
			t.Errorf("parseOrigin(%q) succeeded", bad)
		}
	}
}
