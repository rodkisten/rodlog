package rodlog

import (
 "strings"
 "github.com/rodkisten/rodlog/ui"
)

// goTestTree tracks only explicit lifecycle events. Unattributed output
// remains in the ordinary stream rather than being assigned to a test.
type goTestTree struct { active map[string]bool }

func (g *goTestTree) render(text string, opts Options) (string,bool) {
 clean:=strings.TrimRight(text,"\r\n")
 run:=goTestRun.FindStringSubmatch(clean)
 result:=goTestResult.FindStringSubmatch(clean)
 if run==nil && result==nil { return text,false }
 if g.active==nil { g.active=make(map[string]bool) }
 name:=""
 branch:="├─ "
 if run!=nil {
  name=run[3]
  if len(g.active)>=4096 { clear(g.active) }
  g.active[name]=true
 } else {
  name=result[3]
  if !g.active[name] { return text,false }
  delete(g.active,name)
  branch="╰─ "
 }
 depth:=strings.Count(name,"/")
 if depth>8 { depth=8 }
 rail:="│  "
 if opts.ASCIISymbols { rail="|  "; if result!=nil { branch="\\- " } else { branch="+- " } }
 rendered,ok:=renderPrismGoTest(text,opts)
 if !ok { return text,false }
 terminal:=prismTerminal(opts.SemanticColors,opts.Color)
 prefix:=terminal.Render(ui.Line(ui.Step,ui.Border,ui.Span{Text:strings.Repeat(rail,depth)+branch}))
 return prefix+strings.TrimLeft(rendered," \t"),true
}
