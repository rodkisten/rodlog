package rodlog

import ("testing";"strings")

func TestPrismTAPContext(t *testing.T){
 var s prismTestSummary
 s.observe("TAP version 13",Generic)
 s.observe("# pass 1",Generic)
 s.observe("# fail 0",Generic)
 if got:=s.render(Options{});!strings.Contains(got,"1 passed")||!strings.Contains(got,"0 failed"){t.Fatal(got)}
 s.observe("STEP Go test",Generic)
 s.observe("# pass 99",Generic)
 if s.tap["passed"]!=1{t.Fatal(s.tap)}
}
