package rodlog

import (
 "io"
 "strings"
 "github.com/charmbracelet/x/ansi"
)

// emitPrism applies shared viewport and spacing rules to visual collector output.
// Raw and structured streams do not enter this surface.
func (sp *streamProcessor) emitPrism(rendered string) error {
 if rendered == "" { return nil }
 if sp.isDefaultColoredTransform() {
  rendered = string(sp.spacing.apply([]byte(wrapPrismSurface(rendered, sp.opts.ViewportWidth))))
 }
 _, err := io.WriteString(sp.dst, rendered)
 return err
}

// wrapPrismSurface aligns wrapped status messages beneath their message column.
func wrapPrismSurface(rendered string,width int) string {
 if width<24{return wrapViewport(rendered,width)}
 lines:=strings.Split(rendered,"\n")
 for i,line:=range lines{
  badge:=prismPill.FindString(line)
  if badge==""{lines[i]=ansi.Wrap(line,width,"");continue}
  prefix:=badge
  rest:=strings.TrimPrefix(line,badge)
  if strings.HasPrefix(rest," "){prefix+=" ";rest=rest[1:]}
  indent:=ansi.StringWidth(prefix)
  if indent>=width-16 && indent<=width && strings.TrimSpace(rest)!="" {
   lines[i]=strings.TrimSuffix(prefix," ")+"\n  "+strings.ReplaceAll(ansi.Wrap(rest,width-2,""),"\n","\n  ")
   continue
  }
  if indent>=width-8{lines[i]=wrapViewport(line,width);continue}
  lines[i]=prefix+strings.ReplaceAll(ansi.Wrap(rest,width-indent,""),"\n","\n"+strings.Repeat(" ",indent))
 }
 return strings.Join(lines,"\n")
}
