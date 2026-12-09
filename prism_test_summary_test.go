package rodlog

import ("testing";"strings")

func TestPrismReportedTotals(t *testing.T) {
 var s prismTestSummary
 s.observe("Tests 1 failed | 3 passed (4)",Vitest)
 s.observe("Tests 1 failed | 3 passed (4)",Vitest)
 s.observe("# pass 1",NodeTest)
 s.observe("# fail 1",NodeTest)
 got:=s.render(Options{})
 if !strings.Contains(got,"3 passed · 1 failed") || strings.Contains(got,"0 skipped") || !strings.Contains(got,"1 passed · 1 failed"){t.Fatal(got)}
}
