package rodlog

import (
 "strings"
 "testing"
 "github.com/charmbracelet/x/ansi"
 "github.com/rodkisten/rodlog/ui"
)

func TestPrismHangingBadge(t *testing.T){
 terminal:=prismTerminal(SemanticColors{},true)
 line:=terminal.StatusBadge("ERROR",ui.Error)+" a long assertion message with multiple words\n"
 got:=strings.Split(ansi.Strip(wrapPrismSurface(line,24)),"\n")
 if len(got)<3||!strings.HasPrefix(got[1],strings.Repeat(" ",10)){t.Fatal(got)}
}
