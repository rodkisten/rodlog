package main

import (
	"strings"
	"testing"

	"github.com/rodkisten/rodlog/diagnostics"
)

func TestShellSourceUnderline(t *testing.T) {
	d := diagnostics.Analyze("zsh", "error: unknown option 'verbsoe'", 129)
	frame := renderShellSource(d, "git status --verbsoe")
	if !strings.Contains(frame, "^^^^^^^^^") {
		t.Fatalf("missing error span: %q", frame)
	}
}
