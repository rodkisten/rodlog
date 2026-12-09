package rodlog

import (
 "strings"
 "testing"
 "github.com/charmbracelet/x/ansi"
)

func TestDockerGoTreeIsolation(t *testing.T){
 s:=newDockerBuildSteps()
 s.opts=Options{Mode:Transform,Color:true,ViewportWidth:80}
 s.numbers["21"]=1
 s.numbers["22"]=2
 s.formatChildLine("21","0.1","=== RUN TestAdd")
 s.formatChildLine("22","0.2","=== RUN TestAdd")
 got:=s.formatChildLine("21","0.3","--- PASS: TestAdd (0.01s)")
 if !strings.Contains(ansi.Strip(got),"PASS") {t.Fatal(got)}
 if s.goTrees["21"].active["TestAdd"] || !s.goTrees["22"].active["TestAdd"] {t.Fatal("cross-step lifecycle leak")}
 s.formatChildLine("22","0.4","--- FAIL: TestAdd (0.02s)")
 if s.goTrees["22"].active["TestAdd"] {t.Fatal("test remained active")}
}
