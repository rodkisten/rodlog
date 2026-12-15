package ui

import "testing"

func TestTokenizeField(t *testing.T) {
	for _, tc := range []struct {
		key, value string
		role Role
	}{
		{"status", "online", Success},
		{"state", "offline", Warning},
		{"level", "error", Error},
		{"path", "README", File},
		{"version", "1.2.3-beta", Version},
		{"duration_ms", "120", Duration},
		{"url", "https://example.com", URL},
	} {
		got := TokenizeField(tc.key, tc.value)
		if len(got) != 1 || got[0].Role != tc.role || got[0].Text != tc.value {
			t.Fatalf("%s: %#v", tc.key, got)
		}
	}
}
