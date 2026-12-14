package rodlog

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestTerminalHangingIndent(t *testing.T) {
	line := "  \x1b[31mExpected a valid configuration token for this workspace\x1b[0m\r\n"
	got := wrapTerminalSemantic(line, 32)
	if !terminalFitsViewport(got, 32) {
		t.Fatalf("overflow: %q", got)
	}
	rows := strings.Split(strings.TrimSuffix(ansi.Strip(got), "\r\n"), "\r\n")
	if len(rows) < 2 {
		t.Fatal("expected continuation")
	}
	for _, row := range rows[1:] {
		if !strings.HasPrefix(row, "    ") {
			t.Fatalf("missing indentation: %q", row)
		}
	}
	if strings.Join(strings.Fields(ansi.Strip(got)), " ") != strings.Join(strings.Fields(ansi.Strip(line)), " ") {
		t.Fatal("words changed")
	}
}
