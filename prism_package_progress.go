package rodlog

import (
 "strings"
)

// bufferPackageProgress coalesces only consecutive, unprefixed snapshots.
// Workspace and Docker origins retain their existing rendering.
func (sp *streamProcessor) bufferPackageProgress(text string)(bool,error){
 if !sp.isDefaultColoredTransform() || sp.opts.Detail!=DetailCompact{return false,nil}
 clean:=strings.TrimRight(text,"\r\n")
 if packageProgress.MatchString(clean) && (sp.currentTool==PNPM || sp.opts.Tool==PNPM || Detect(text)==PNPM){
  sp.packageProgressPending=text
  if strings.HasSuffix(clean,", done"){return true,sp.flushPackageProgress()}
  return true,nil
 }
 return false,sp.flushPackageProgress()
}

func (sp *streamProcessor) flushPackageProgress()error{
 if sp.packageProgressPending==""{return nil}
 text:=sp.packageProgressPending
 sp.packageProgressPending=""
 rendered,ok:=renderPrismPackages(text,PNPM,sp.opts)
 if !ok{rendered=text}
 return sp.emitPrism(rendered)
}
