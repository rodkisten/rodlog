package rodlog

import (
 "strings"
 "github.com/rodkisten/rodlog/ui"
)

func (sp *streamProcessor) bufferPackageTree(text string)(bool,error){
 if !sp.isDefaultColoredTransform() || sp.opts.Detail!=DetailCompact{return false,nil}
 clean:=strings.TrimSpace(text)
 if len(sp.packageTree)>0 {
  if (strings.HasPrefix(clean,"+ ")||strings.HasPrefix(clean,"- ")) && len(sp.packageTree)<maxCardLines && sp.packageTreeBytes+len(text)<=maxCardBytes {
   sp.packageTree=append(sp.packageTree,text);sp.packageTreeBytes+=len(text);return true,nil
  }
  if err:=sp.flushPackageTree();err!=nil{return false,err}
 }
 if sp.currentTool!=PNPM && sp.opts.Tool!=PNPM{return false,nil}
 switch clean {
 case "dependencies:","devDependencies:","optionalDependencies:":
  sp.packageTree=[]string{text};sp.packageTreeBytes=len(text);return true,nil
 }
 return false,nil
}

func (sp *streamProcessor) flushPackageTree()error{
 if len(sp.packageTree)==0{return nil}
 lines:=sp.packageTree;sp.packageTree=nil;sp.packageTreeBytes=0
 terminal:=prismTerminal(sp.opts.SemanticColors,true)
 children:=make([]ui.Node,0,len(lines)-1)
 for _,line:=range lines[1:]{
  clean:=strings.TrimSpace(line);role:=ui.Success
  if strings.HasPrefix(clean,"- "){role=ui.Warning}
  children=append(children,ui.ResultLine(role,clean))
 }
 rendered:=terminal.OriginBadge(ui.PNPM,prismOriginPalette(sp.opts))+" "+terminal.Render(ui.Tree(ui.StepLine(strings.TrimSpace(lines[0])),children...))+"\n"
 if sp.opts.ASCIISymbols { rendered=strings.Join(lines,"") }
 return sp.emitPrism(rendered)
}
