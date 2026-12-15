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
  return renderPNPMProgressGrid(m,text[len(clean):],opts),true
 case tool==PNPM && strings.HasPrefix(clean,"Done in "):
  return terminal.ResponsiveProcessBadge(prismOrigin(tool),"SUCCESS",ui.Success,prismOriginPalette(opts),opts.ViewportWidth)+" "+terminal.Render(ui.Line(ui.Result,ui.Text,pnpmSummarySpans(clean)...))+text[len(clean):],true
 case tool==NPM && npmInstallResult.MatchString(clean):role=ui.Success
 default:return text,false
 }
 return terminal.ResponsiveProcessBadge(prismOrigin(tool),"SUCCESS",role,prismOriginPalette(opts),opts.ViewportWidth)+" "+terminal.Render(ui.ProgressLine("",clean,role))+text[len(clean):],true
}
