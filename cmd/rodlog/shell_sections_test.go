package main

import (
	"io"
	"strings"
	"testing"
)

func TestShellDiagnosticSections(t *testing.T) {
	got := shellDiagnosticSections(io.Discard, []CommandChoice{{Name: "build", Description: "Compile package"}}, "OUTPUT · stderr\n  failed")
	for _, want := range []string{"Available subcommands", "build", "Compile package", "OUTPUT · stderr", "failed"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %q", want, got)
		}
	}
	if shellDiagnosticSections(io.Discard, nil, "") != "" {
		t.Fatal("empty sections must not render")
	}
}
