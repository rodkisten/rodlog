package rodlog

import (
 "strings"
 "testing"
)

func TestPrismGoTestLifecycle(t *testing.T) {
 for _, tc:=range []struct{input,want string}{
 {"=== RUN   TestCart/sub\n","RUN TestCart/sub"},
 {"=== PAUSE TestCart/sub\n","PAUSE TestCart/sub"},
 {"=== CONT  TestCart/sub\n","CONT TestCart/sub"},
 {"    --- PASS: TestCart/sub (0.01s)\n","PASS TestCart/sub (0.01s)"},
 {"--- FAIL: TestCart (0.02s)\n","FAIL TestCart (0.02s)"},
 {"--- SKIP: TestOptional (0.00s)\n","SKIP TestOptional (0.00s)"},
 } {
  got,ok:=renderPrismGoTest(tc.input,Options{})
  if !ok || !strings.Contains(got,tc.want) || !strings.HasSuffix(got,"\n") { t.Fatalf("%q: %q",tc.input,got) }
 }
}
