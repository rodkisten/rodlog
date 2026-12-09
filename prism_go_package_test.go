package rodlog

import ("testing";"strings";"github.com/charmbracelet/x/ansi")

func TestGoPackageResults(t *testing.T){
 for _,tc:=range []struct{input,want string}{
 {"ok\texample.com/math\t0.010s\n","PASS     example.com/math 0.010s"},
 {"FAIL\texample.com/cart\t0.030s\n","FAIL     example.com/cart 0.030s"},
 {"ok\texample.com/math\t(cached)\n","PASS     example.com/math (cached)"},
 {"?\texample.com/empty\t[no test files]\n","SKIP     example.com/empty [no test files]"},
 }{
  got,ok:=renderGoPackageResult(tc.input,Options{Color:true})
  if !ok||strings.TrimSpace(strings.TrimPrefix(ansi.Strip(got)," GO     "))!=tc.want{t.Fatalf("%q",got)}
 }
}
