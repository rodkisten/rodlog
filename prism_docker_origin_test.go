package rodlog

import ("strings";"testing")

func TestDockerResumedSessionOrigin(t *testing.T){
 s:=newDockerBuildSteps()
 s.numbers["21"]=1
 s.numbers["22"]=2
 s.visibleKey="22"
 got:=s.labelSessionOutput("21","Packages: +42\n")
 if !strings.Contains(got,"continued (#21)")||!strings.Contains(got,"Packages: +42"){t.Fatal(got)}
 if got:=s.labelSessionOutput("21","next\n");got!="next\n"{t.Fatal(got)}
}
