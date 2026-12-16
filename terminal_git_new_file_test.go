package rodlog

import (
 "testing"
 "github.com/charmbracelet/x/ansi"
)

func TestGitDiffNewFileState(t *testing.T) {
 s := TerminalStream{}
 opts := Options{Color:true}
 for _, line := range []string{"diff --git a/a.go b/a.go", "new file mode 100644", "index 0000000..1234567", "--- /dev/null", "+++ b/a.go", "@@ -0,0 +1 @@", "+package main"} {
  got,ok := s.terminalGitDiff(line+"\n",opts)
  if !ok || ansi.Strip(got)!=line+"\n" {t.Fatalf("%q: %q",line,got)}
 }
}
