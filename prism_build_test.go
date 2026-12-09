package rodlog

import (
 "strings"
 "testing"
 "github.com/charmbracelet/x/ansi"
)

func TestPrismBuildResults(t *testing.T) {
 for _, source := range []string{"STEP compile\n","PASS tests (2s)\n","FAIL build\n"} {
  got,ok := renderPrismBuild(source,Options{Color:true})
  if !ok || !strings.Contains(got,"\x1b[") || strings.Join(strings.Fields(ansi.Strip(got))," ") != strings.Join(strings.Fields(source)," ") || !strings.HasSuffix(got,"\n") { t.Errorf("unexpected result %q",got) }
 }
}
