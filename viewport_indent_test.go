package rodlog

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestViewportHangingIndent(t *testing.T) {
	got := wrapViewport("  expected a string but received an integer value", 24)
	lines := strings.Split(got, "\n")
	if len(lines) < 2 {
		t.Fatal("expected wrapped lines")
	}
	for _, line := range lines {
		if !strings.HasPrefix(line, "  ") || ansi.StringWidth(line) > 24 {
			t.Fatalf("invalid continuation: %q", line)
		}
	}
}

func TestViewportPreservesSourceGutter(t *testing.T) {
	input := "  12 │ const longVariableName = someFunction()"
	if got := wrapViewport(input, 20); got != input {
		t.Fatalf("source gutter changed: %q", got)
	}
}
