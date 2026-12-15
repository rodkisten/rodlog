package rodlog

import (
 "regexp"
 "strings"
 "github.com/rodkisten/rodlog/ui"
)

var packageProgress = regexp.MustCompile(`^Progress: resolved ([0-9]+), reused ([0-9]+), downloaded ([0-9]+), added ([0-9]+)(, done)?$`)
var pnpmDependency = regexp.MustCompile(`^([+-]) (\S+) (\S+)(?: \((\S+) is available\))?(?:\s+(.+))?$`)
var npmInstallResult = regexp.MustCompile(`^(added|removed|changed) [0-9]+ packages?\b.*$`)

// renderPrismPackages preserves reported counts and durations.
func renderPrismPackages(text string, tool Tool, opts Options)(string,bool){
 if !opts.Color { colored:=opts;colored.Color=true;_,ok:=renderPrismPackages(text,tool,colored);return text,ok }
 clean:=strings.TrimRight(text,"\r\n")
 terminal:=prismTerminal(opts.SemanticColors,opts.Color)
 role:=ui.Info
 switch {
 case tool==PNPM && pnpmDependency.MatchString(clean):
  m:=pnpmDependency.FindStringSubmatch(clean)
  change:=ui.PackageAdded
  if m[1]=="-" { change=ui.PackageRemoved }
  spans:=[]ui.Span{{Text:m[1]+" ",Role:change},{Text:m[2],Role:change}}
  ending:=text[len(clean):]
  left:=terminal.Render(ui.Line(ui.Progress,ui.Text,spans...))
  metadata:=[]ui.Span{{Text:m[3],Role:ui.Version}}
  if m[4]!="" { metadata=append(metadata,ui.Span{Text:" → "+m[4]+" available",Role:ui.AvailableVersion}) }
  right:=terminal.Render(ui.Line(ui.Progress,ui.Text,metadata...))
  row:=terminalMetadataPair(left,right,opts.ViewportWidth,ending)
  if m[5]!="" {
   workspace:=terminal.Render(ui.Line(ui.Progress,ui.Text,ui.Span{Text:"└ "+m[5],Role:ui.Accent}))
   row=terminalMetadataPair(row,workspace,opts.ViewportWidth,ending)
  }
  return row+ending,true
 case tool==PNPM && packageProgress.MatchString(clean):
  m:=packageProgress.FindStringSubmatch(clean)
  roles:=[]ui.Role{ui.Info,ui.Accent,ui.Primary,ui.Success}
  labels:=[]string{"resolved","reused","downloaded","added"}
  spans:=[]ui.Span{{Text:"Progress: ",Role:ui.Text}}
  for i,label:=range labels{
   if i>0{sep:=", "; if opts.ViewportWidth>0 && opts.ViewportWidth<80 { sep="\n  " }; spans=append(spans,ui.Span{Text:sep,Role:ui.Muted})}
   countRole:=roles[i];if m[i+1]=="0"{countRole=ui.Muted}
   spans=append(spans,ui.Span{Text:label+" ",Role:ui.Text},ui.Span{Text:m[i+1],Role:countRole})
  }
  if m[5]!=""{spans=append(spans,ui.Span{Text:", ",Role:ui.Muted},ui.Span{Text:"done",Role:ui.Success})}
  return terminal.OriginBadge(ui.PNPM,prismOriginPalette(opts))+" "+terminal.Render(ui.Line(ui.Progress,ui.Text,spans...))+text[len(clean):],true
 case tool==PNPM && strings.HasPrefix(clean,"Done in "):role=ui.Success
 case tool==NPM && npmInstallResult.MatchString(clean):role=ui.Success
 default:return text,false
 }
 return terminal.ProcessBadge(prismOrigin(tool),"SUCCESS",role,prismOriginPalette(opts))+" "+terminal.Render(ui.ProgressLine("",clean,role))+text[len(clean):],true
}
