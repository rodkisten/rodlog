package rodlog

import (
 "regexp"
 "strings"
 "github.com/rodkisten/rodlog/ui"
)

var pythonException=regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.]*(Error|Exception|Interrupt|Exit|Warning)(:.*)?$`)

func (sp *streamProcessor) bufferPythonTrace(text string)(bool,error){
 if !sp.isDefaultColoredTransform(){return false,nil}
 clean:=strings.TrimSpace(text)
 header:=clean=="Traceback (most recent call last):"
 if len(sp.pythonTrace)>0 {
  exception:=pythonException.MatchString(clean)
  continuation:=exception || strings.HasPrefix(text," ") || strings.HasPrefix(text,"\t")
  if continuation && len(sp.pythonTrace)<maxCardLines && sp.pythonTraceBytes+len(text)<=maxCardBytes {
   sp.pythonTrace=append(sp.pythonTrace,text);sp.pythonTraceBytes+=len(text)
   if exception{return true,sp.flushPythonTrace()}
   return true,nil
  }
  if err:=sp.flushPythonTrace();err!=nil{return false,err}
 }
 if !header{return false,nil}
 sp.pythonTrace=[]string{text};sp.pythonTraceBytes=len(text)
 return true,nil
}

func (sp *streamProcessor) flushPythonTrace()error{
 if len(sp.pythonTrace)==0{return nil}
 lines:=sp.pythonTrace;sp.pythonTrace=nil;sp.pythonTraceBytes=0
 terminal:=prismTerminal(sp.opts.SemanticColors,true)
 var out strings.Builder
 out.WriteString(terminal.ProcessBadge(ui.Python,"ERROR",ui.Error,prismOriginPalette(sp.opts))+" "+strings.TrimSpace(lines[0])+"\n")
 for _,line:=range lines[1:]{
  clean:=strings.TrimSpace(line);role:=ui.Text
  if strings.HasPrefix(line,"    ") && !strings.HasPrefix(clean,"File ") && strings.Trim(clean,"^~ ")!="" && !pythonException.MatchString(clean) { out.WriteString(prismSource(line,"python",sp.opts)); continue }
  if strings.HasPrefix(clean,"File "){role=ui.Location}
  if pythonException.MatchString(clean){role=ui.Error}
  out.WriteString(terminal.Render(ui.Line(ui.Diagnostic,role,ui.Span{Text:line})))
 }
 sp.counts[Error]++
 return sp.emitPrism(out.String())
}
