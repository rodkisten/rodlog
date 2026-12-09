package rodlog

import (
 "fmt"
 "strings"
 "testing"
 "github.com/charmbracelet/x/ansi"
 "github.com/rodkisten/rodlog/ui"
)

func TestPrismVisualContract(t *testing.T){
 for _,width:=range []int{24,44,80,120}{
  t.Run(fmt.Sprint(width),func(t *testing.T){
   opts:=Options{Color:true,Mode:Transform,ViewportWidth:width}
   terminal:=prismTerminal(opts.SemanticColors,true)
   var spacing prismSpacing
   first:=terminal.StatusBadge("INFO",ui.Info)+" starting\n"
   second:=terminal.StatusBadge("ERROR",ui.Error)+" failure\n"
   got:=ansi.Strip(string(spacing.apply([]byte(first)))+string(spacing.apply([]byte(second))))
   if got!=" INFO     starting\n\n ERROR    failure\n"{t.Fatalf("spacing snapshot: %q",got)}
   summary:=prismDiagnosticSummary(opts,2,0,1)
   for _,line:=range strings.Split(summary,"\n"){
    if ansi.StringWidth(line)>width{t.Fatalf("summary exceeds viewport: %q",line)}
   }
   source:="12345 |     let value = \"界\";\n"
   if ansi.Strip(prismSource(source,"rust",opts))!=source{t.Fatal("source changed")}
  })
 }
}
