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
 if sp.currentTool!=NodeTest && sp.opts.Tool!=NodeTest && Detect(text)!=NodeTest && !sp.testSummary.tapActive {return false,nil}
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
 out.WriteString(terminal.ProcessBadge(ui.NodeJS,"ERROR",ui.Error,prismOriginPalette(sp.opts))+" "+strings.TrimSpace(lines[0])+"\n")
 for _,line:=range lines[1:] {
  out.WriteString(renderTAPField(line,terminal))
 }
 // Assertion cards are presentation; runner totals are the test outcome source.
 return sp.emitPrism(out.String())
}

// renderTAPField styles known fields without parsing or rewriting YAML values.
func renderTAPField(line string, terminal ui.Terminal) string {
 clean:=strings.TrimSpace(line)
 if clean=="---" || clean=="..." {return terminal.Render(ui.Line(ui.Diagnostic,ui.Muted,ui.Span{Text:line}))}
 key,_,ok:=strings.Cut(clean,":")
 if !ok{return line}
 role:=ui.Text
 switch key {
 case "expected":role=ui.Success
 case "actual","error":role=ui.Error
 case "duration_ms","failureType","operator":role=ui.Muted
 case "location","stack":role=ui.Location
 case "code":role=ui.Accent
 default:return line
 }
 i:=strings.Index(line,":")+1
 return terminal.Render(ui.Line(ui.Diagnostic,ui.Text,ui.Span{Text:line[:i],Role:ui.Muted},ui.Span{Text:line[i:],Role:role}))
}
