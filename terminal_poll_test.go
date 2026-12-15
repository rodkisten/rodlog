package rodlog

import (
	"strings"
	"testing"
	"github.com/charmbracelet/x/ansi"
)

func TestSupervisorPoll(t *testing.T) {
	line := "[012/180] supervisor=inactive result=success runtime=2a4ea6112e9c30584bc22d732800a7733cae5e0f\r\n"
	for _, width := range []int{24,40,58,80,120} {
		got, ok := terminalPollLine(line, Options{Color:true,ViewportWidth:width})
		if !ok || !terminalFitsViewport(got,width) || !strings.Contains(ansi.Strip(got),"inactive") {
			t.Fatalf("width %d: %q",width,got)
		}
	}
	if got,_ := terminalPollLine(line,Options{}); got != line { t.Fatal("raw changed") }
}
