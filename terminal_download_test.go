package rodlog

import (
	"strings"
	"testing"
	"github.com/charmbracelet/x/ansi"
)

func TestTerminalDownloadResponsive(t *testing.T) {
	line := "|"+strings.Repeat("■",56)+strings.Repeat(" ",24)+"| 70% of 206.2 MiB\r\n"
	for _, width := range []int{24,40,58,80,120} {
		got, ok := terminalDownloadLine(line, Options{Color:true,ViewportWidth:width})
		if !ok || !terminalFitsViewport(got,width-1) || !strings.Contains(ansi.Strip(got),"70%") || !strings.HasSuffix(got,"\r\n") {
			t.Fatalf("width %d: %q",width,got)
		}
	}
	if got, _ := terminalDownloadLine(line,Options{}); got != line { t.Fatal("raw changed") }
}
