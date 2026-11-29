package main

import (
	"testing"

	"github.com/rodkisten/rodlog/diagnostics"
)

func TestFriendlyShellError(t *testing.T) {
	for _, tc := range []struct {
		message string
		title   string
	}{
		{"read-only variable: status", "READ-ONLY VARIABLE"},
		{"unexpected EOF while looking for matching quote", "SYNTAX ERROR"},
		{"integer expression expected", "EXPECTED A NUMBER"},
		{"no such file or directory", "PATH NOT FOUND"},
	} {
		title, explanation, advice := friendlyShellError(diagnostics.Diagnostic{Shell: "zsh", Message: tc.message})
		if title != tc.title || explanation == "" || advice == "" {
			t.Errorf("unexpected diagnosis for %q: %s", tc.message, title)
		}
	}
}
