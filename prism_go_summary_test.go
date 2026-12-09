package rodlog

import (
 "strings"
 "testing"
)

func TestGoPackageSummary(t *testing.T) {
 var s prismTestSummary
 for _,line:=range []string{"ok\texample/a\t0.1s","FAIL\texample/b\t0.2s","?\texample/c\t[no test files]","FAIL","PASS"} {
  s.observe(line,GoCompiler)
 }
 s.observe("ok example/d 0.1s",Generic)
 got:=s.render(Options{})
 for _,want:=range []string{"Go packages","1 passed","1 failed","1 skipped"} {
  if !strings.Contains(got,want) { t.Fatalf("missing %q: %s",want,got) }
 }
}
