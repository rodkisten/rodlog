package rodlog

import (
 "testing"
 "github.com/charmbracelet/x/ansi"
)

func TestPrismTAPFieldIntegrity(t *testing.T){
 terminal:=prismTerminal(SemanticColors{},true)
 for _,line:=range []string{"  expected: 4\n","  actual: 3\n","  error: 'a: b'\n","  stack: |-\n","    at demo.js:4:2\n","  unknown: true\n","  ---\n","  ...\n"}{
  if got:=ansi.Strip(renderTAPField(line,terminal));got!=line{t.Fatalf("%q != %q",got,line)}
 }
}
