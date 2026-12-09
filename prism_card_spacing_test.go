package rodlog

import (
 "testing"
 "strings"
 "github.com/charmbracelet/x/ansi"
 "github.com/rodkisten/rodlog/ui"
)

func TestPrismCardSpacing(t *testing.T){
 terminal:=prismTerminal(SemanticColors{},true)
 card:=terminal.StatusBadge("ERROR",ui.Error)+" assertion\n  Expected: 4\n  Received: 3\n"
 for _,prefix:=range []string{"test failed\n","test failed\n\n",terminal.StatusBadge("INFO",ui.Info)+" test failed\n"}{
  var spacing prismSpacing
  got:=ansi.Strip(string(spacing.apply([]byte(prefix)))+string(spacing.apply([]byte(card))))
  if !strings.Contains(got,"\n\n ERROR")||strings.Contains(got,"\n\n\n")||strings.Contains(got,"assertion\n\n"){t.Fatalf("%q",got)}
 }
}
