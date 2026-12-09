package rodlog

import ("bytes";"strings";"testing")

func TestPackageDependencyTree(t *testing.T){
 var out bytes.Buffer
 sp:=newStreamProcessor(Options{Color:true,Mode:Transform,Detail:DetailCompact,Tool:PNPM},nil,&out)
 for _,line:=range []string{"dependencies:\n","+ vite 8.3.8\n","devDependencies:\n","- old-tool 1.0.0\n","+ typescript 6.0.0\n"}{
  ok,err:=sp.bufferPackageTree(line);if !ok||err!=nil{t.Fatal(ok,err)}
 }
 if err:=sp.flushPackageTree();err!=nil{t.Fatal(err)}
 for _,want:=range []string{"dependencies:","devDependencies:","+ vite 8.3.8","- old-tool 1.0.0","+ typescript 6.0.0"}{if !strings.Contains(out.String(),want){t.Fatal(out.String())}}
}
