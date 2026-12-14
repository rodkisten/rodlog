package rodlog

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestTerminalSemanticWrap(t *testing.T) {
	line := "\x1b[31m" + strings.Repeat("界abc", 20) + "\x1b[0m\r\n"
	for _, width := range []int{40, 58, 80, 120} {
		got := wrapTerminalSemantic(line, width)
		if !terminalFitsViewport(got, width) {
			t.Fatalf("overflow at %d: %q", width, got)
		}
		if strings.ReplaceAll(strings.ReplaceAll(ansi.Strip(got), "\r\n  ", ""), "\r\n", "") != strings.ReplaceAll(ansi.Strip(line), "\r\n", "") {
			t.Fatal("text changed")
		}
		if strings.Contains(strings.ReplaceAll(got, "\r\n", ""), "\n") {
			t.Fatal("lost CRLF")
		}
	}
	raw := "\x1b[2J" + strings.Repeat("a", 80)
	if wrapTerminalSemantic(raw, 40) != raw {
		t.Fatal("unsafe control modified")
	}
}

func TestTerminalComposerWrap(t *testing.T) {
	s := TerminalStream{Width: func() int { return 40 }}
	line := "src/index.ts(2,4): error TS2322: Type 'number' is not assignable to type 'string'.\n"
	if got := s.composeTerminalLine(line); !terminalFitsViewport(got, 40) {
		t.Fatalf("diagnostic overflow: %q", got)
	}
	raw := strings.Repeat("a", 100) + "\n"
	if got := s.composeTerminalLine(raw); got != highlightTerminalLine(raw, s.Colors) {
		t.Fatal("generic fallback wrapped")
	}
}
