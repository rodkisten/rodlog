package rodlog

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestTerminalGitStat(t *testing.T) {
	line := " apps/api/src/index.ts | 12 +++++---\r\n"
	for _, width := range []int{24, 40, 80} {
		got, ok := terminalGitStat(line, Options{Color:true, ViewportWidth:width})
		if !ok || !terminalFitsViewport(got,width) || !strings.Contains(ansi.Strip(got),"+++++---") {
			t.Fatalf("width %d: %q",width,got)
		}
	}
	got, ok := terminalGitStat(line, Options{})
	if !ok || got != line { t.Fatal("raw changed") }
}
