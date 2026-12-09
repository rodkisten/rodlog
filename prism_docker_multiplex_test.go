package rodlog

import ("strings";"testing")

func TestDockerMultiplexOrigin(t *testing.T){
 s:=newDockerBuildSteps()
 s.opts=Options{Mode:Transform,Detail:DetailCompact,Color:true}
 s.format("#21 [build 1/2] RUN echo first\n")
 s.format("#22 [build 2/2] RUN echo second\n")
 got,_:=s.format("#21 0.1 first output\n")
 if !strings.Contains(got,"continued (#21)"){t.Fatal(got)}
 got,_=s.format("#21 0.2 more output\n")
 if strings.Contains(got,"continued"){t.Fatal(got)}
 got,_=s.format("#22 DONE 1.0s\n")
 if !strings.Contains(got,"continued (#22)"){t.Fatal(got)}
}
