package rodlog

import (
 "testing"
 "github.com/charmbracelet/x/ansi"
)

func TestPrismNativeDiagnosticBadge(t *testing.T){
 for _,level:=range []Level{Error,Warning,Success,Info}{
  label,role:=prismDiagnosticStatus(level)
  got:=prismTerminal(SemanticColors{},true).StatusBadge(label,role)
  if ansi.StringWidth(got)!=9{t.Fatalf("%s: %q",label,got)}
 }
}
