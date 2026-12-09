package rodlog

import ("bytes";"testing";"strings";"github.com/charmbracelet/x/ansi")

func TestPackageProgressCollector(t *testing.T){
 var out bytes.Buffer
 sp:=newStreamProcessor(Options{Color:true,Mode:Transform,Detail:DetailCompact,Tool:PNPM},nil,&out)
 for _,line:=range []string{"Progress: resolved 42, reused 30, downloaded 0, added 0\n","Progress: resolved 42, reused 30, downloaded 12, added 42, done\n"}{
  ok,err:=sp.bufferPackageProgress(line);if !ok||err!=nil{t.Fatal(ok,err)}
 }
 if strings.Contains(ansi.Strip(out.String()),"downloaded 0")||!strings.Contains(ansi.Strip(out.String()),"downloaded 12"){t.Fatal(out.String())}
}
