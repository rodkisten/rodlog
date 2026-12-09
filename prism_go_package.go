package rodlog

import (
 "regexp"
 "strings"
 "github.com/rodkisten/rodlog/ui"
)

var goPackageResult=regexp.MustCompile(`^(ok|FAIL|\?)[\t ]+(\S+)[\t ]+(.+)package rodlog

import (
 "regexp"
 "strings"
 "github.com/rodkisten/rodlog/ui"
)

var goPackageResult=regexp.MustCompile()

func renderGoPackageResult(text string,opts Options)(string,bool){
 clean:=strings.TrimRight(text,"\r\n")
 terminal:=prismTerminal(opts.SemanticColors,opts.Color)
 if m:=goPackageResult.FindStringSubmatch(clean);m!=nil{
  label,role:="PASS",ui.Success
  if m[1]=="FAIL"{label,role="FAIL",ui.Error}
  if m[1]=="?"{label,role="SKIP",ui.Muted}
  return terminal.ProcessBadge(ui.Go,label,role,prismOriginPalette(opts))+" "+m[2]+" "+terminal.Render(ui.Line(ui.Result,ui.Muted,ui.Span{Text:m[3]}))+text[len(clean):],true
 }
 if clean=="PASS"||clean=="FAIL"{
  role:=ui.Success;if clean=="FAIL"{role=ui.Error}
  return terminal.ProcessBadge(ui.Go,clean,role,prismOriginPalette(opts))+text[len(clean):],true
 }
 return text,false
}
