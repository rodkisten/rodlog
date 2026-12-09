package rodlog

import (
 "strings"
 "testing"
)

func TestPrismVitestResults(t *testing.T) {
 for _, input:=range []string{" ✓ src/math.test.ts (2 tests) 4ms\n"," ❯ src/cart.test.ts (2 tests | 1 failed) 8ms\n","   × calculates total\n"} {
  got,ok:=renderPrismVitestResult(input,Options{})
  if !ok || !strings.HasSuffix(got,"\n") { t.Fatal(input,got) }
 }
 for _, input:=range []string{" FAIL  src/cart.test.ts > cart > calculates total"," ❯ src/cart.test.ts:12:18","AssertionError: expected 3 to be 4"} {
  if _,ok:=renderPrismVitestResult(input,Options{}); ok { t.Fatal(input) }
 }
}
