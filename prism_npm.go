package rodlog

import (
 "strings"
 "github.com/rodkisten/rodlog/ui"
)

// renderPrismNPMCard preserves every nonempty npm message in input order.
func renderPrismNPMCard(lines []string,opts Options) string {
 if len(lines)==0{return ""}
 terminal:=prismTerminal(opts.SemanticColors,opts.Color)
 var out strings.Builder
 out.WriteString(terminal.ProcessBadge(ui.NPM,"ERROR",ui.Error,ui.DefaultOriginPalette())+" NPM ERROR\n")
 for _,line:=range lines{
  content:=normalizeNPMLine(line)
  if content==""{continue}
  if path,ok:=strings.CutPrefix(content,npmLogLocationMsg);ok{
   out.WriteString(terminal.Render(ui.Line(ui.Diagnostic,ui.Location,ui.Span{Text:"  Debug log: "+strings.TrimSpace(path)+"\n"})))
  }else if strings.HasPrefix(content,npmCommandPrefix){
   out.WriteString("  $ "+highlightShellCommandAST(content,opts)+"\n")
  }else{
   out.WriteString("  "+content+"\n")
  }
 }
 return out.String()
}
