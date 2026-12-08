package rodlog

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestAvailableColumns(t *testing.T) {
	if got := AvailableColumns(44, 4, 2, 2); got != 36 { t.Fatalf("got %d", got) }
	if got := AvailableColumns(24, 30); got != 1 { t.Fatalf("got %d", got) }
	if got := AvailableColumns(0, 2); got != 0 { t.Fatalf("got %d", got) }
}

func TestCompactViewport(t *testing.T) {
	input := "\x1b[32m" + strings.Repeat("界 emoji 🌻 words ", 12) + "\x1b[0m\n"
	for _, width := range []int{32, 40, 44, 60, 80, 120} {
		got := wrapViewport(input, width)
		for _, line := range strings.Split(got, "\n") {
			if ansi.StringWidth(line) > width { t.Errorf("width %d exceeded: %q", width, line) }
		}
		if !strings.Contains(got, "\x1b[32m") || !strings.HasSuffix(got, "\n") { t.Errorf("format lost at %d", width) }
	}
}

func TestViewportPreservesCarriageReturn(t *testing.T) {
	input := strings.Repeat("progress", 10) + "\r"
	if got := wrapViewport(input, 32); got != input { t.Fatal("progress output modified") }
}
