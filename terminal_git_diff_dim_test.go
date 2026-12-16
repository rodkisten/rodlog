package rodlog

import (
 "strings"
 "testing"
 "github.com/charmbracelet/x/ansi"
)

func TestGitDiffDimDeletion(t *testing.T) {
 s:=TerminalStream{}
 opts:=Options{Color:true}
 s.terminalGitDiff("diff --git a/a.ts b/a.ts\r\n",opts)
 s.terminalGitDiff("+++ b/a.ts\r\n",opts)
 removed:="-const old = true;\r\n"
 got,ok:=s.terminalGitDiff(removed,opts)
 if !ok || !strings.Contains(got,"\x1b[2m") || ansi.Strip(got)!=removed {t.Fatal(got)}
 added,_:=s.terminalGitDiff("+const next = true;\r\n",opts)
 if strings.HasPrefix(added,"\x1b[2m") {t.Fatal(added)}
 raw,_:=s.terminalGitDiff(removed,Options{})
 if raw!=removed {t.Fatal(raw)}
}
