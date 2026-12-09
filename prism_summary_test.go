package rodlog

import (
 "strings"
 "testing"
 "github.com/charmbracelet/x/ansi"
)

func TestPrismDiagnosticSummary(t *testing.T) {
 got := ansi.Strip(prismDiagnosticSummary(Options{Color:true,ASCIISymbols:true},2,1,2))
 for _, want := range []string{"3 diagnostics","2 affected groups","2 errors","1 warning",strings.Repeat("-",28)} {
  if !strings.Contains(got,want) { t.Errorf("missing %q in %q",want,got) }
 }
 if !strings.HasSuffix(got,"\n") { t.Fatal("missing newline") }
}
