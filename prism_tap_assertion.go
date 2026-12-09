package rodlog

import (
 "strings"
 "github.com/rodkisten/rodlog/ui"
)

func (sp *streamProcessor) bufferTAPAssertion(text string) (bool,error) {
 if !sp.isDefaultColoredTransform() { return false,nil }
 clean:=strings.TrimSpace(text)
 if len(sp.tapAssertion)>0 {
  if len(sp.tapAssertion)==1 && clean!="---" {
   if err:=sp.flushTAPAssertion();err!=nil{return false,err}
  } else if len(sp.tapAssertion)<maxCardLines && sp.tapAssertionBytes+len(text)<=maxCardBytes && (clean=="---" || clean=="..." || strings.HasPrefix(text," ") || strings.HasPrefix(text,"\t")) {
   sp.tapAssertion=append(sp.tapAssertion,text)
   sp.tapAssertionBytes+=len(text)
   if clean=="..." { return true,sp.flushTAPAssertion() }
   return true,nil
  } else if err:=sp.flushTAPAssertion();err!=nil{return false,err}
 }
 m:=tapResult.FindStringSubmatch(strings.TrimRight(text,"\r\n"))
 if m==nil || m[2]!="not ok" || len(text)>maxCardBytes || strings.Contains(strings.ToUpper(m[4]),"# TODO") || strings.Contains(strings.ToUpper(m[4]),"# SKIP") {return false,nil}
 if sp.currentTool!=NodeTest && sp.opts.Tool!=NodeTest && Detect(text)!=NodeTest {return false,nil}
 sp.tapAssertion=[]string{text}
 sp.tapAssertionBytes=len(text)
 return true,nil
}

func (sp *streamProcessor) flushTAPAssertion() error {
 if len(sp.tapAssertion)==0{return nil}
 lines:=sp.tapAssertion
 sp.tapAssertion=nil
 sp.tapAssertionBytes=0
 terminal:=prismTerminal(sp.opts.SemanticColors,true)
 var out strings.Builder
 out.WriteString(terminal.StatusBadge("ERROR",ui.Error)+" "+strings.TrimSpace(lines[0])+"\n")
 for _,line:=range lines[1:] {
  clean:=strings.TrimSpace(line)
  role:=ui.Text
  if strings.HasPrefix(clean,"expected:"){role=ui.Success}
  if strings.HasPrefix(clean,"actual:"){role=ui.Error}
  if strings.HasPrefix(clean,"duration_ms:"){role=ui.Muted}
  out.WriteString(terminal.Render(ui.Line(ui.Diagnostic,role,ui.Span{Text:line})))
 }
 // Assertion cards are presentation; runner totals are the test outcome source.
 return sp.emitPrism(out.String())
}
