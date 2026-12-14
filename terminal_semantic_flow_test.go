package rodlog

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestTerminalSemanticWordFlow(t *testing.T) {
	line := "\x1b[31mExpected a valid configuration token\x1b[0m\n"
	got := wrapTerminalSemantic(line, 24)
	if !terminalFitsViewport(got, 24) {
		t.Fatalf("overflow: %q", got)
	}
	plain := ansi.Strip(got)
	if !strings.Contains(plain, "configuration") {
		t.Fatalf("word split: %q", plain)
	}
	if strings.Join(strings.Fields(plain), " ") != strings.Join(strings.Fields(ansi.Strip(line)), " ") {
		t.Fatal("words changed")
	}
}
