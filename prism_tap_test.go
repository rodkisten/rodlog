package rodlog

import ("testing";"strings")

func TestPrismTAP(t *testing.T) {
 for _, line:=range []string{"ok 1 - adds numbers\n","not ok 2 - validates input\n","ok 3 - optional # SKIP unavailable\n"} {
  got,ok:=renderPrismTAP(line,Options{})
  if !ok || !strings.HasSuffix(got,line) { t.Fatal(got) }
 }
 if _,ok:=renderPrismTAP("  expected: 4",Options{});ok { t.Fatal("detail consumed") }
}
