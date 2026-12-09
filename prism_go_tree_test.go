package rodlog

import (
 "strings"
 "testing"
)

func TestGoTreeParallelIdentity(t *testing.T) {
 var g goTestTree
 for _, line:=range []string{"=== RUN   TestA/sub\n","=== RUN   TestB\n","=== PAUSE TestA/sub\n","=== CONT  TestA/sub\n"} { if _,ok:=g.render(line,Options{}); !ok { t.Fatal(line) } }
 got,ok:=g.render("--- PASS: TestB (0.01s)\n",Options{})
 if !ok || !strings.Contains(got,"╰─ ") || !g.active["TestA/sub"] { t.Fatal(got) }
 if _,ok:=g.render("--- PASS: Unknown (0.01s)\n",Options{}); ok { t.Fatal("orphan result connected") }
}
