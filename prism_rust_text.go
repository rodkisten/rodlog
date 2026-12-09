package rodlog

import (
 "regexp"
 "strings"
 "github.com/rodkisten/rodlog/ui"
)

var rustTextHeader=regexp.MustCompile(`^(error|warning)\[([A-Z][0-9]+)\]:\s*(.+)$`)

func (sp *streamProcessor) bufferRustText(text string)(bool,error){
 if !sp.isDefaultColoredTransform(){return false,nil}
 clean:=strings.TrimSpace(text)
 header:=rustTextHeader.MatchString(clean)
 if len(sp.rustText)>0 {
  continuation:=clean=="" || strings.HasPrefix(clean,"-->") || strings.HasPrefix(clean,":::") || strings.HasPrefix(clean,"|") || strings.HasPrefix(clean,"=") || (len(text)>0 && (text[0]==' ' || text[0]=='\t'))
  if !header && continuation && len(sp.rustText)<maxCardLines && sp.rustTextBytes+len(text)<=maxCardBytes {
   sp.rustText=append(sp.rustText,text);sp.rustTextBytes+=len(text);return true,nil
  }
  if err:=sp.flushRustText();err!=nil{return false,err}
 }
 if !header || len(text)>maxCardBytes{return false,nil}
 sp.rustText=[]string{text};sp.rustTextBytes=len(text)
 return true,nil
}

func (sp *streamProcessor) flushRustText()error{
 if len(sp.rustText)==0{return nil}
 lines:=sp.rustText;sp.rustText=nil;sp.rustTextBytes=0
 m:=rustTextHeader.FindStringSubmatch(strings.TrimSpace(lines[0]))
 role,level:=ui.Error,Error
 if m[1]=="warning"{role,level=ui.Warning,Warning}
 terminal:=prismTerminal(sp.opts.SemanticColors,true)
 var out strings.Builder
 out.WriteString(terminal.ProcessBadge(ui.Rust,strings.ToUpper(m[1]),role,prismOriginPalette(sp.opts))+" "+m[2]+": "+m[3]+"\n")
 for _,line:=range lines[1:]{
  if rustSourceRow.MatchString(strings.TrimRight(line,"\r\n")) { out.WriteString(prismSource(line,"rust",sp.opts)); continue }
  clean:=strings.TrimSpace(line);r:=ui.Text
  if strings.HasPrefix(clean,"-->") || strings.HasPrefix(clean,":::"){r=ui.Location}
  if strings.HasPrefix(clean,"= help:"){r=ui.Success}
  if strings.HasPrefix(clean,"= note:"){r=ui.Info}
  out.WriteString(terminal.Render(ui.Line(ui.Diagnostic,r,ui.Span{Text:line})))
 }
 sp.counts[level]++
 return sp.emitPrism(out.String())
}
