package rodlog

import (
 "strings"

 "github.com/rodkisten/rodlog/ui"
)

// bufferVitestAssertion collects only explicit assertion continuations.
func (sp *streamProcessor) bufferVitestAssertion(text string) (bool,error) {
 if !sp.isDefaultColoredTransform() { return false,nil }
 clean:=strings.TrimSpace(text)
 header:=strings.HasPrefix(clean,"FAIL ") && strings.Contains(clean," > ")
 if len(sp.vitestAssertion)>0 {
  continuation:=strings.HasPrefix(clean,"AssertionError:") || strings.HasPrefix(clean,"Expected:") || strings.HasPrefix(clean,"Received:") || strings.HasPrefix(clean,"❯ ")
  if continuation && len(sp.vitestAssertion)<maxCardLines && sp.vitestAssertionBytes+len(text)<=maxCardBytes {
   sp.vitestAssertion=append(sp.vitestAssertion,text)
   sp.vitestAssertionBytes+=len(text)
   return true,nil
  }
  if err:=sp.flushVitestAssertion(); err!=nil { return false,err }
 }
 if !header || len(text)>maxCardBytes || (sp.currentTool!=Vitest && sp.opts.Tool!=Vitest) { return false,nil }
 sp.vitestAssertion=[]string{text}
 sp.vitestAssertionBytes=len(text)
 return true,nil
}

func (sp *streamProcessor) flushVitestAssertion() error {
 if len(sp.vitestAssertion)==0 { return nil }
 lines:=sp.vitestAssertion
 sp.vitestAssertion=nil
 sp.vitestAssertionBytes=0
 terminal:=prismTerminal(sp.opts.SemanticColors,true)
 var out strings.Builder
 out.WriteString(terminal.ProcessBadge(ui.Vitest,"ERROR",ui.Error,prismOriginPalette(sp.opts))+" "+strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(lines[0]),"FAIL "))+"\n")
 for _, line:=range lines[1:] {
  clean:=strings.TrimSpace(line)
  role:=ui.Text
  if strings.HasPrefix(clean,"Expected:") { role=ui.Success }
  if strings.HasPrefix(clean,"Received:") { role=ui.Error }
  if strings.HasPrefix(clean,"❯ ") { role=ui.Location }
  out.WriteString(terminal.Render(ui.Line(ui.Diagnostic,role,ui.Span{Text:"  "+clean+"\n"})))
 }
 // Assertion cards are presentation; runner totals are the test outcome source.
 return sp.emitPrism(out.String())
}
