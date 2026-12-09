package rodlog

import "testing"

func TestPrismPackages(t *testing.T){
 for _,tc:=range []struct{tool Tool;line string}{
 {PNPM,"Progress: resolved 42, reused 30, downloaded 12, added 42, done\n"},
 {PNPM,"Done in 1.2s using pnpm v12.0.0\n"},
 {NPM,"added 42 packages in 2s\n"},
 }{
  got,ok:=renderPrismPackages(tc.line,tc.tool,Options{})
  if !ok || got!=tc.line{t.Fatal(got)}
 }
 if _,ok:=renderPrismPackages("npm error lifecycle failed",NPM,Options{});ok{t.Fatal("error consumed")}
}
