package rodlog

import (
 "testing"
 "strings"
 "github.com/rodkisten/rodlog/ui"
)

func TestCargoSummaryRoles(t *testing.T) {
 line:="test result: ok. 42 passed; 0 failed; 1 ignored; 0 measured; 0 filtered out; finished in 0.12s"
 want:=map[string]ui.Role{"42 passed":ui.Success,"0 failed":ui.Muted,"1 ignored":ui.Warning,"0.12s":ui.Duration}
 var out strings.Builder
 for _,s:=range cargoSummarySpans(line) {
  out.WriteString(s.Text)
  if role,ok:=want[s.Text];ok {if s.Role!=role {t.Fatal(s)};delete(want,s.Text)}
 }
 if out.String()!=line || len(want)!=0 {t.Fatal(out.String(),want)}
 raw,ok:=terminalRustSummary(line+"\r\n",Options{})
 if !ok || raw!=line+"\r\n" {t.Fatal(raw)}
 for _,s:=range cargoSummarySpans("test result: FAILED. 0 passed; 2 failed") {
  if s.Text=="2 failed" && s.Role!=ui.Error {t.Fatal(s)}
 }
}
