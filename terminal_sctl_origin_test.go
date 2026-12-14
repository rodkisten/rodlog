package rodlog

import "testing"

func TestTerminalSCTLOrigin(t *testing.T) {
 for _, label := range []string{"SCRIPT CAT SCTL", "SCRIPTCAT", "SCTL BROWSERS"} {
  if got := terminalTitleOrigin(label); string(got) != "SCTL" { t.Fatalf("%s: %s", label, got) }
 }
}
